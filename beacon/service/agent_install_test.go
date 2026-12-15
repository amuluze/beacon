package service

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	servicemiddleware "beacon/service/middleware"
	colliaservice "collia/service"

	"github.com/gofiber/fiber/v2"
)

func TestSafeInstallName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "1", want: true},
		{name: "host-a", want: true},
		{name: "linux", want: true},
		{name: ".", want: false},
		{name: "..", want: false},
		{name: "../host", want: false},
		{name: "", want: false},
	}

	for _, tt := range tests {
		if got := isSafeInstallName(tt.name); got != tt.want {
			t.Fatalf("isSafeInstallName(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestSafeJoinRejectsEscapes(t *testing.T) {
	if _, err := safeJoin("/tmp/beacon", "linux", "amd64", "collia"); err != nil {
		t.Fatalf("expected safe path, got %v", err)
	}
	if _, err := safeJoin("/tmp/beacon", "..", "collia"); err == nil {
		t.Fatal("expected path escape to be rejected")
	}
}

func TestBuildAgentInstallScriptUsesInstallTokenHeader(t *testing.T) {
	script := buildAgentInstallScript("https://beacon.example.com", "1", false)
	if !strings.Contains(script, `X-Install-Token: $TOKEN`) {
		t.Fatal("expected script downloads to use X-Install-Token header")
	}
	if !strings.Contains(script, `/api/v1/host/install/package?arch=$ARCH`) {
		t.Fatal("expected script to download collia binary selected by arch")
	}
	if strings.Contains(script, "curl -k") || strings.Contains(script, "--insecure") {
		t.Fatal("install script must not disable TLS certificate verification")
	}
	if !strings.Contains(script, "umask 077") {
		t.Fatal("install script must use an owner-only umask")
	}
	if !strings.Contains(script, `install -m 0600 "$WORKDIR/config.yml" /etc/collia/config.yml`) {
		t.Fatal("install script must install the collia config with owner-only permissions")
	}
	if !strings.Contains(script, `--ca-file`) || !strings.Contains(script, `--cacert "$CA_FILE"`) {
		t.Fatal("install script must support an explicit CA file for pinned self-signed deployments")
	}
	caIndex := strings.Index(script, `--cacert "$CA_FILE"`)
	plainIndex := strings.Index(script, `curl -fsSL -H "X-Install-Token: $TOKEN"`)
	if caIndex < 0 || plainIndex < 0 || caIndex > plainIndex {
		t.Fatal("install script must try the pinned CA before system trust and must not leak the install token over an unverified first request")
	}
	if !strings.Contains(script, `-o "$2" 2>/dev/null`) {
		t.Fatal("install script must silence intermediate TLS probe failures")
	}
}

func TestBuildAgentInstallScriptSurvivesStopAndStartFailures(t *testing.T) {
	script := buildAgentInstallScript("https://beacon.example.com", "1", false)
	// 首次安装时 collia stop 返回非 0，若不忽略会在 set -e 下中断脚本，探针永远不启动。
	if !strings.Contains(script, "collia stop >/dev/null 2>&1 || true") {
		t.Fatal("expected script to ignore collia stop failure so installation continues")
	}
	if strings.Contains(script, "if collia status >/dev/null 2>&1; then") {
		t.Fatal("expected script to stop guarding on collia status, which returns 0 even when stopped")
	}
	// start 失败必须给出可定位原因与修复方向（RR004）。
	if !strings.Contains(script, "探针启动失败") || !strings.Contains(script, "collia run") {
		t.Fatal("expected script to report actionable diagnostics when collia start fails")
	}
	// 无 systemd 的环境要提前提示，否则用户只看到 [FAILED]。
	if !strings.Contains(script, "未检测到 systemd") {
		t.Fatal("expected script to warn when systemd is unavailable")
	}
	// 下载失败要提示自签证书场景下的 CA 导入方式。
	if !strings.Contains(script, "下载失败") || !strings.Contains(script, "update-ca-certificates") {
		t.Fatal("expected script to explain download failures including self-signed CA guidance")
	}
	// 瞬时传输中断（curl 18）要自动重试，避免一次抖动导致整次安装失败。
	if !strings.Contains(script, `while [ "$attempt" -le 3 ]`) || !strings.Contains(script, "下载中断，2 秒后重试") {
		t.Fatal("expected script to retry transient download failures")
	}
}

func TestBuildAgentInstallScriptDownloadsCertsWhenTLSEnabled(t *testing.T) {
	script := buildAgentInstallScript("https://beacon.example.com", "agent-a", true)
	if !strings.Contains(script, `/api/v1/host/install/certs?node=$NODE`) {
		t.Fatal("expected script to download collia cert package when TLS is enabled")
	}
}

// 安装脚本必须能通过 POSIX shell 语法检查，重试循环等改动不得引入语法错误。
func TestBuildAgentInstallScriptIsValidShell(t *testing.T) {
	script := buildAgentInstallScript("https://beacon.example.com", "agent-a", true)
	cmd := exec.Command("sh", "-n")
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install script has invalid shell syntax: %v\n%s", err, out)
	}
}

func TestBuildColliaConfigUsesPerAgentTokens(t *testing.T) {
	router := &Router{config: &Config{
		Control:      Control{JoinToken: "control-secret"},
		AgentInstall: AgentInstall{Token: "install-secret"},
	}}

	config := router.buildColliaConfig("agent-a")
	wantJoin := deriveAgentToken("control-secret", agentTokenPurposeJoin, "agent-a")
	wantReport := deriveAgentToken("install-secret", agentTokenPurposeReport, "agent-a")
	if !strings.Contains(config, fmt.Sprintf(`join_token: %q`, wantJoin)) {
		t.Fatalf("expected per-agent join token in config, got:\n%s", config)
	}
	if !strings.Contains(config, fmt.Sprintf(`token: %q`, wantReport)) {
		t.Fatalf("expected per-agent report token in config, got:\n%s", config)
	}
	if strings.Contains(config, "control-secret") || strings.Contains(config, "install-secret") {
		t.Fatalf("config must not leak deployment-wide static tokens:\n%s", config)
	}
}

func TestDeriveAgentTokenIsStableAndScoped(t *testing.T) {
	joinA := deriveAgentToken("secret", agentTokenPurposeJoin, "agent-a")
	if joinA == "" || joinA != deriveAgentToken("secret", agentTokenPurposeJoin, "agent-a") {
		t.Fatal("derived token must be stable for the same secret/purpose/agent")
	}
	if joinA == deriveAgentToken("secret", agentTokenPurposeJoin, "agent-b") {
		t.Fatal("different agents must not share a token")
	}
	if joinA == deriveAgentToken("secret", agentTokenPurposeReport, "agent-a") {
		t.Fatal("join and report purposes must not share a token")
	}
	if joinA == deriveAgentToken("rotated", agentTokenPurposeJoin, "agent-a") {
		t.Fatal("rotating the static secret must rotate derived tokens")
	}
	if !validAgentToken("secret", agentTokenPurposeJoin, "agent-a", joinA) {
		t.Fatal("valid derived token was rejected")
	}
	if validAgentToken("secret", agentTokenPurposeJoin, "agent-b", joinA) {
		t.Fatal("derived token must not validate for another agent")
	}
}

func TestBuildColliaConfigUsesControlTLSFlag(t *testing.T) {
	router := &Router{config: &Config{
		Control:      Control{TLS: ControlTLS{Enable: true}},
		AgentInstall: AgentInstall{CertDir: "/etc/collia/certs"},
	}}

	config := router.buildColliaConfig("agent-a")
	if !strings.Contains(config, `enable: true`) {
		t.Fatalf("expected TLS enable flag in config, got:\n%s", config)
	}
	if !strings.Contains(config, `cert_dir: /etc/collia/certs`) {
		t.Fatalf("expected TLS cert dir in config, got:\n%s", config)
	}
}

// TestBuildColliaConfigRoundTripsThroughColliaConfig 用目标 Agent 自己的
// NewConfig 反解析生成的安装配置：任何让 Agent 拒绝启动的模板缺陷（层级、
// 传输安全校验）都必须在这里直接失败，而不是靠子串断言间接覆盖。
// 前置条件：经 go.work 工作区解析 collia 模块；运行时不得设置
// BEACON_CONTROL_* 等会通过全局 viper 覆盖模板解析值的环境变量。
func TestBuildColliaConfigRoundTripsThroughColliaConfig(t *testing.T) {
	t.Run("tcp control target with mTLS", func(t *testing.T) {
		router := &Router{config: &Config{
			Control: Control{TLS: ControlTLS{Enable: true}, JoinToken: "control-secret"},
			AgentInstall: AgentInstall{
				Token:         "install-secret",
				PublicBaseURL: "https://beacon.example.com",
				CertDir:       "/etc/collia/certs",
			},
		}}

		path := filepath.Join(t.TempDir(), "collia.yml")
		if err := os.WriteFile(path, []byte(router.buildColliaConfig("node-01")), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := colliaservice.NewConfig(path, colliaservice.Prefix("/"))
		if err != nil {
			t.Fatalf("generated config must satisfy collia's own validation: %v", err)
		}
		if cfg.Control.Server != "beacon.example.com:17000" {
			t.Fatalf("expected control.server=beacon.example.com:17000, got %q", cfg.Control.Server)
		}
		if !cfg.Control.TLS.Enable {
			t.Fatal("expected control.tls.enable=true parsed from the generated config")
		}
		if cfg.Control.TLS.CertDir != "/etc/collia/certs" {
			t.Fatalf("expected control.tls.cert_dir=/etc/collia/certs, got %q", cfg.Control.TLS.CertDir)
		}
		if cfg.Control.TLS.ServerName != "beacon/collia" {
			t.Fatalf("expected control.tls.server_name=beacon/collia, got %q", cfg.Control.TLS.ServerName)
		}
		if cfg.Control.JoinToken != deriveAgentToken("control-secret", agentTokenPurposeJoin, "node-01") {
			t.Fatalf("control.join_token = %q, want per-agent derived token", cfg.Control.JoinToken)
		}
		if cfg.Task.Report.Token != deriveAgentToken("install-secret", agentTokenPurposeReport, "node-01") {
			t.Fatalf("task.report.token = %q, want per-agent derived token", cfg.Task.Report.Token)
		}
	})

	t.Run("unix socket single-node target", func(t *testing.T) {
		const socket = "/data/beacon/data/control/collia.sock"
		router := &Router{config: &Config{
			AgentInstall: AgentInstall{
				Token:         "install-secret",
				PublicBaseURL: "https://beacon.example.com",
				ControlSocket: socket,
			},
			Control: Control{TLS: ControlTLS{Enable: true}},
		}}

		path := filepath.Join(t.TempDir(), "collia.yml")
		if err := os.WriteFile(path, []byte(router.buildColliaConfig("node-01")), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := colliaservice.NewConfig(path, colliaservice.Prefix("/"))
		if err != nil {
			t.Fatalf("generated config must satisfy collia's own validation: %v", err)
		}
		if cfg.Control.Server != "unix://"+socket {
			t.Fatalf("expected control.server=unix://%s, got %q", socket, cfg.Control.Server)
		}
		if cfg.Control.TLS.Enable {
			t.Fatal("unix target must disable agent mTLS")
		}
	})
}

func TestAgentInstallEndpointsResetSuccessStatus(t *testing.T) {
	packageDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(packageDir, "amd64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(packageDir, "certs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "amd64", colliaBinaryName), []byte("collia"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "certs", "node-01.tar.gz"), []byte("certs"), 0o644); err != nil {
		t.Fatal(err)
	}

	router := &Router{config: &Config{
		Control: Control{},
		AgentInstall: AgentInstall{
			Enable:     true,
			Token:      "install-secret",
			PackageDir: packageDir,
		},
	}}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Status(http.StatusNotFound)
		return c.Next()
	})
	app.Get("/api/v1/host/install", router.AgentInstallScript)
	app.Get("/api/v1/host/install/package", router.AgentInstallPackage)
	app.Get("/api/v1/host/install/config", router.AgentInstallConfig)
	app.Get("/api/v1/host/install/certs", router.AgentInstallCerts)

	tests := []struct {
		name  string
		path  string
		token bool
	}{
		{name: "script", path: "/api/v1/host/install?node=node-01"},
		{name: "package", path: "/api/v1/host/install/package?arch=amd64", token: true},
		{name: "config", path: "/api/v1/host/install/config?node=node-01", token: true},
		{name: "certs", path: "/api/v1/host/install/certs?node=node-01", token: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.token {
				req.Header.Set("X-Install-Token", "install-secret")
			}
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatal(err)
			}
			if err := resp.Body.Close(); err != nil {
				t.Fatalf("close response body: %v", err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
			}
		})
	}
}

func TestCommonAuthSkipperAllowsAgentReport(t *testing.T) {
	var skipped bool
	app := fiber.New()
	app.Get("/api/v1/host/report", func(c *fiber.Ctx) error {
		skipped = servicemiddleware.SkipHandler(c, servicemiddleware.AllowPathPrefixSkipper(commonAuthSkipperPaths...))
		return c.SendStatus(http.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/host/report", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if !skipped {
		t.Fatal("agent report endpoint must bypass user JWT middleware and use its install-token authentication")
	}
}

func TestAgentInstallRejectsQueryTokenFallback(t *testing.T) {
	router := &Router{config: &Config{AgentInstall: AgentInstall{Enable: true, Token: "install-secret"}}}
	app := fiber.New()
	app.Get("/api/v1/host/install/config", router.AgentInstallConfig)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/host/install/config?node=node-01&token=install-secret", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("query token status = %d, want 401", resp.StatusCode)
	}
}

func TestAgentInstallCAEndpointAndFingerprint(t *testing.T) {
	certDir := t.TempDir()
	config := &Config{
		Control: Control{TLS: ControlTLS{Enable: true, CertDir: certDir}},
		AgentInstall: AgentInstall{
			Enable:     true,
			Token:      "install-secret",
			TLSEnable:  true,
			PackageDir: t.TempDir(),
		},
	}
	router := &Router{config: config, certManager: NewCertManager(config)}
	if err := router.certManager.EnsureControlCerts(); err != nil {
		t.Fatalf("ensure control certs: %v", err)
	}

	app := fiber.New()
	// 模拟生产环境的静态文件中间件：未命中的路径会先写入 404，
	// 后续的 SendFile 处理器必须显式恢复 200。
	app.Use(func(c *fiber.Ctx) error {
		c.Status(http.StatusNotFound)
		return c.Next()
	})
	app.Get("/api/v1/host/install/ca", router.AgentInstallCA)
	app.Post("/api/v1/host/get_install_token", router.AgentInstallToken)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/host/install/ca", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	caBody, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(caBody), "BEGIN CERTIFICATE") {
		t.Fatalf("CA endpoint status=%d body=%q", resp.StatusCode, string(caBody[:min(len(caBody), 80)]))
	}

	resp, err = app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/host/get_install_token", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("token endpoint status = %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Token         string `json:"token"`
		CAFingerprint string `json:"ca_fingerprint"`
		ExpiresAt     int64  `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	// 默认 TTL 下端点签发短时令牌，静态令牌不再直接暴露。
	if !strings.HasPrefix(payload.Token, "bpit.") {
		t.Fatalf("token payload must be ephemeral, got %q", payload.Token)
	}
	if payload.ExpiresAt <= 0 {
		t.Fatalf("ephemeral token must carry expires_at, got %d", payload.ExpiresAt)
	}
	if len(payload.CAFingerprint) != 64 {
		t.Fatalf("unexpected fingerprint payload: %+v", payload)
	}
}
func TestAgentInstallCertsGeneratesWhenTLSEnabled(t *testing.T) {
	certDir := t.TempDir()
	packageDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(packageDir, "amd64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "amd64", colliaBinaryName), []byte("collia"), 0o755); err != nil {
		t.Fatal(err)
	}

	router := &Router{config: &Config{
		Control: Control{TLS: ControlTLS{Enable: true, CertDir: certDir}},
		AgentInstall: AgentInstall{
			Enable:     true,
			Token:      "install-secret",
			PackageDir: packageDir,
			TLSEnable:  true,
		},
	}}
	router.certManager = NewCertManager(router.config)

	app := fiber.New()
	app.Get("/api/v1/host/install/certs", router.AgentInstallCerts)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/host/install/certs?node=node-01", nil)
	req.Header.Set("X-Install-Token", "install-secret")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	pkgPath := filepath.Join(packageDir, "certs", "node-01.tar.gz")
	if _, err := os.Stat(pkgPath); err != nil {
		t.Fatalf("agent cert package not generated: %v", err)
	}
}

func TestIssueAndVerifyEphemeralInstallToken(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	token, expiresAt, err := issueEphemeralInstallToken("install-secret", 1800, "node-01", now)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	if expiresAt != now.Unix()+1800 {
		t.Fatalf("expiresAt = %d, want %d", expiresAt, now.Unix()+1800)
	}
	if !strings.HasPrefix(token, "bpit.") {
		t.Fatalf("token %q must carry the ephemeral prefix", token)
	}
	if node, scoped, ok := verifyEphemeralInstallToken("install-secret", token, now.Add(1799*time.Second)); !ok || !scoped || node != "node-01" {
		t.Fatalf("valid node-bound token verify = (%q, %v, %v), want (node-01, true, true)", node, scoped, ok)
	}
	if _, _, ok := verifyEphemeralInstallToken("install-secret", token, now.Add(1801*time.Second)); ok {
		t.Fatal("expired token must be rejected")
	}
	if _, _, ok := verifyEphemeralInstallToken("other-secret", token, now); ok {
		t.Fatal("token minted under a different static token must be rejected")
	}
	if _, _, ok := verifyEphemeralInstallToken("install-secret", token+"x", now); ok {
		t.Fatal("tampered token must be rejected")
	}
	if _, _, ok := verifyEphemeralInstallToken("install-secret", "bpit.oops", now); ok {
		t.Fatal("malformed token must be rejected")
	}
	if _, _, ok := verifyEphemeralInstallToken("install-secret", "plain-static-token", now); ok {
		t.Fatal("non-ephemeral format must not verify as ephemeral")
	}

	// 未绑定 node 的兼容令牌仍然有效，并明确标记为未绑定。
	legacy, _, err := issueEphemeralInstallToken("install-secret", 1800, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if node, scoped, ok := verifyEphemeralInstallToken("install-secret", legacy, now); !ok || scoped || node != "" {
		t.Fatalf("legacy verify = (%q, %v, %v), want (empty, false, true)", node, scoped, ok)
	}
}

func TestAgentInstallTokenEndpointIssuesEphemeralToken(t *testing.T) {
	router := &Router{config: &Config{AgentInstall: AgentInstall{Enable: true, Token: "install-secret", TokenTTL: 600}}}
	app := fiber.New()
	app.Post("/api/v1/host/get_install_token", router.AgentInstallToken)
	app.Get("/api/v1/host/install/config", router.AgentInstallConfig)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/host/get_install_token", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("token endpoint status = %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Token     string `json:"token"`
		ExpiresAt int64  `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if !strings.HasPrefix(payload.Token, "bpit.") {
		t.Fatalf("token = %q, want ephemeral format", payload.Token)
	}
	if payload.ExpiresAt <= time.Now().Unix() {
		t.Fatalf("expires_at = %d, must be in the future", payload.ExpiresAt)
	}

	// 短时令牌必须能通过安装期受信端点。
	installReq := httptest.NewRequest(http.MethodGet, "/api/v1/host/install/config?node=node-01", nil)
	installReq.Header.Set("X-Install-Token", payload.Token)
	installResp, err := app.Test(installReq, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = installResp.Body.Close() }()
	if installResp.StatusCode != http.StatusOK {
		t.Fatalf("install config with ephemeral token = %d, want 200", installResp.StatusCode)
	}
}

func TestAgentInstallTokenBindsToNode(t *testing.T) {
	router := &Router{config: &Config{AgentInstall: AgentInstall{Enable: true, Token: "install-secret", TokenTTL: 600}}}
	app := fiber.New()
	app.Post("/api/v1/host/get_install_token", router.AgentInstallToken)
	app.Get("/api/v1/host/install/config", router.AgentInstallConfig)
	app.Get("/api/v1/host/install/package", router.AgentInstallPackage)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/host/get_install_token?node=node-01", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var payload struct {
		Token string `json:"token"`
		Node  string `json:"node"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if payload.Node != "node-01" || !strings.HasPrefix(payload.Token, "bpit.") {
		t.Fatalf("scoped token response = %+v", payload)
	}

	for _, tc := range []struct {
		node string
		want int
	}{
		{"node-01", http.StatusOK},
		{"node-02", http.StatusUnauthorized},
	} {
		installReq := httptest.NewRequest(http.MethodGet, "/api/v1/host/install/config?node="+tc.node, nil)
		installReq.Header.Set("X-Install-Token", payload.Token)
		installResp, err := app.Test(installReq, -1)
		if err != nil {
			t.Fatal(err)
		}
		installResp.Body.Close()
		if installResp.StatusCode != tc.want {
			t.Fatalf("config for %s with node-01 token = %d, want %d", tc.node, installResp.StatusCode, tc.want)
		}
	}

	// package 端点同样要求匹配 node；脚本已携带 node 参数。
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/api/v1/host/install/package?arch=amd64&node=node-01", http.StatusOK},
		{"/api/v1/host/install/package?arch=amd64&node=node-02", http.StatusUnauthorized},
	} {
		// 未配置 package 文件时匹配 node 会走到 404；只要不是 401 即证明令牌链通过。
		pkgReq := httptest.NewRequest(http.MethodGet, tc.path, nil)
		pkgReq.Header.Set("X-Install-Token", payload.Token)
		pkgResp, err := app.Test(pkgReq, -1)
		if err != nil {
			t.Fatal(err)
		}
		pkgResp.Body.Close()
		if tc.want == http.StatusUnauthorized {
			if pkgResp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("%s status = %d, want 401", tc.path, pkgResp.StatusCode)
			}
		} else if pkgResp.StatusCode == http.StatusUnauthorized {
			t.Fatalf("%s rejected matching node", tc.path)
		}
	}
}

func TestAgentInstallTokenLegacyModeReturnsStaticToken(t *testing.T) {
	router := &Router{config: &Config{AgentInstall: AgentInstall{Enable: true, Token: "install-secret", TokenTTL: -1}}}
	app := fiber.New()
	app.Post("/api/v1/host/get_install_token", router.AgentInstallToken)

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/host/get_install_token", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var payload struct {
		Token     string `json:"token"`
		ExpiresAt int64  `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if payload.Token != "install-secret" {
		t.Fatalf("legacy mode token = %q, want static token", payload.Token)
	}
	if payload.ExpiresAt != 0 {
		t.Fatalf("legacy mode must omit expires_at, got %d", payload.ExpiresAt)
	}
}

// TestUpgradeInstallTokenIssuerBindsAgentAndIgnoresCompatMode 验证升级路径
// 即使安装端点处于静态令牌兼容模式（TokenTTL<0）也签发绑定当前 Agent 的
// 短时令牌，绝不下发明文静态令牌。
func TestUpgradeInstallTokenIssuerBindsAgentAndIgnoresCompatMode(t *testing.T) {
	const staticToken = "install-secret"
	for _, ttl := range []int{0, -1} {
		t.Run(fmt.Sprintf("ttl=%d", ttl), func(t *testing.T) {
			issuer := newUpgradeTokenIssuer(AgentInstall{Token: staticToken, TokenTTL: ttl})
			now := time.Now()
			token, err := issuer("node-01")
			if err != nil {
				t.Fatalf("issue token: %v", err)
			}
			if token == staticToken || !strings.HasPrefix(token, ephemeralInstallTokenPrefix) {
				t.Fatalf("upgrade token = %q, want a short-lived token distinct from the static token", token)
			}
			node, scoped, ok := verifyEphemeralInstallToken(staticToken, token, now)
			if !ok || !scoped || node != "node-01" {
				t.Fatalf("verify = (%q, %v, %v), want (node-01, true, true)", node, scoped, ok)
			}
			if _, _, ok := verifyEphemeralInstallToken(staticToken, token, now.Add(defaultInstallTokenTTLSeconds*time.Second+time.Minute)); ok {
				t.Fatal("upgrade token must expire with the default positive TTL")
			}
		})
	}

	issuer := newUpgradeTokenIssuer(AgentInstall{Token: staticToken, TokenTTL: -1})
	for _, agentID := range []string{"", "../escape", "-bad", "bad/agent"} {
		if _, err := issuer(agentID); err == nil {
			t.Fatalf("issuer accepted unsafe agent id %q", agentID)
		}
	}

	if issuer := newUpgradeTokenIssuer(AgentInstall{Token: "  ", TokenTTL: 0}); issuer != nil {
		t.Fatal("empty static install token must leave the updater issuer unconfigured")
	}
}

func TestBuildColliaConfigUsesUnixSocket(t *testing.T) {
	const socket = "/data/beacon/data/control/collia.sock"
	router := &Router{config: &Config{
		AgentInstall: AgentInstall{
			Enable:        true,
			Token:         "install-secret",
			PublicBaseURL: "https://beacon.example.com",
			ControlSocket: socket,
		},
		Control: Control{TLS: ControlTLS{Enable: true}},
	}}
	cfg := router.buildColliaConfig("node-01")
	if !strings.Contains(cfg, "server: unix://"+socket) {
		t.Fatalf("agent config must use the unix socket target:\n%s", cfg)
	}
	if !strings.Contains(cfg, "enable: false") {
		t.Fatalf("unix target must disable agent mTLS:\n%s", cfg)
	}
	if !strings.Contains(cfg, "url: \"https://beacon.example.com/api/v1/host/report\"") {
		t.Fatalf("HTTP report fallback must stay available:\n%s", cfg)
	}
	if strings.Contains(cfg, "enable: true") {
		t.Fatalf("unix target must not request agent certificates:\n%s", cfg)
	}
}

func TestBuildColliaConfigEmbedsUpgradePublicKey(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(pub)
	router := &Router{config: &Config{
		AgentInstall: AgentInstall{Enable: true, Token: "install-secret", PublicBaseURL: "https://beacon.example.com"},
		AgentUpdate:  AgentUpdate{PublicKey: encoded},
	}}
	cfg := router.buildColliaConfig("node-01")
	if !strings.Contains(cfg, fmt.Sprintf("upgrade_public_key: %q", encoded)) {
		t.Fatalf("agent config must pin the release public key, got:\n%s", cfg)
	}

	router.config.AgentUpdate.PublicKey = ""
	cfg = router.buildColliaConfig("node-01")
	if strings.Contains(cfg, "upgrade_public_key") {
		t.Fatalf("unconfigured public key must not be written into agent config:\n%s", cfg)
	}

	// 轮换重叠窗口：逗号分隔的两把公钥写成 YAML 列表并逐项引用。
	second, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secondEncoded := base64.StdEncoding.EncodeToString(second)
	router.config.AgentUpdate.PublicKey = encoded + "," + secondEncoded
	cfg = router.buildColliaConfig("node-01")
	if !strings.Contains(cfg, "upgrade_public_keys:") {
		t.Fatalf("multi-key config must use the list field, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, fmt.Sprintf("- %q", encoded)) || !strings.Contains(cfg, fmt.Sprintf("- %q", secondEncoded)) {
		t.Fatalf("multi-key config must list both keys, got:\n%s", cfg)
	}
	if strings.Contains(cfg, "upgrade_public_key: \"") {
		t.Fatalf("multi-key config must not emit the single-key field:\n%s", cfg)
	}
}
