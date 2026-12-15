package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"beacon/pkg/fiberx"

	"github.com/gofiber/fiber/v2"
)

const defaultAgentInstallPackageDir = "/app/downloads/collia"

const colliaBinaryName = "collia"

const (
	// ephemeralInstallTokenPrefix 标识短时安装令牌；静态令牌永不携带该前缀。
	ephemeralInstallTokenPrefix = "bpit."
	// defaultInstallTokenTTLSeconds 是 TokenTTL 未配置时的默认有效期（30 分钟）。
	defaultInstallTokenTTLSeconds = 1800
)

// issueEphemeralInstallToken 签发短时安装令牌：
//   - 未指定 node（兼容模式）：bpit.<expires>.<nonce>.<sig>
//   - 指定 node：bpit.<expires>.<base64url(node)>.<nonce>.<sig>
//
// HMAC 密钥即静态安装令牌——轮换静态令牌会同时吊销全部已签发短时令牌。
// 带 node 的令牌只能用于该节点的 config/certs 等安装端点。
func issueEphemeralInstallToken(staticToken string, ttlSeconds int, node string, now time.Time) (string, int64, error) {
	if staticToken == "" {
		return "", 0, errors.New("static install token not configured")
	}
	if ttlSeconds <= 0 {
		return "", 0, errors.New("install token ttl must be positive")
	}
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce); err != nil {
		return "", 0, fmt.Errorf("read randomness: %w", err)
	}
	expiresAt := now.Unix() + int64(ttlSeconds)
	body := ephemeralInstallTokenPrefix + strconv.FormatInt(expiresAt, 10)
	if node != "" {
		body += "." + base64.RawURLEncoding.EncodeToString([]byte(node))
	}
	body += "." + base64.RawURLEncoding.EncodeToString(nonce)
	mac := hmac.New(sha256.New, []byte(staticToken))
	mac.Write([]byte(body))
	return body + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), expiresAt, nil
}

// verifyEphemeralInstallToken 校验短时安装令牌，返回令牌绑定的 node
// （空表示未绑定）与是否通过。任何失败都不区分原因，避免泄露校验细节。
func verifyEphemeralInstallToken(staticToken, raw string, now time.Time) (node string, scoped bool, ok bool) {
	if !strings.HasPrefix(raw, ephemeralInstallTokenPrefix) {
		return "", false, false
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 4 && len(parts) != 5 {
		return "", false, false
	}
	expPart := parts[1]
	noncePart := ""
	sigPart := ""
	if len(parts) == 4 {
		noncePart = parts[2]
		sigPart = parts[3]
	} else {
		encodedNode, err := base64.RawURLEncoding.DecodeString(parts[2])
		if err != nil || !isSafeInstallName(string(encodedNode)) {
			return "", false, false
		}
		node = string(encodedNode)
		scoped = true
		noncePart = parts[3]
		sigPart = parts[4]
	}
	expiresAt, err := strconv.ParseInt(expPart, 10, 64)
	if err != nil || now.Unix() >= expiresAt {
		return "", false, false
	}
	nonce, err := base64.RawURLEncoding.DecodeString(noncePart)
	if err != nil || len(nonce) == 0 || len(nonce) > 64 {
		return "", false, false
	}
	gotSig, err := base64.RawURLEncoding.DecodeString(sigPart)
	if err != nil {
		return "", false, false
	}
	mac := hmac.New(sha256.New, []byte(staticToken))
	mac.Write([]byte(strings.Join(parts[:len(parts)-1], ".")))
	if subtle.ConstantTimeCompare(gotSig, mac.Sum(nil)) != 1 {
		return "", false, false
	}
	return node, scoped, true
}

const (
	// agentTokenPrefix 标识按 Agent 派生的长期节点令牌，避免安装配置下发
	// 全局静态 install/report token。
	agentTokenPrefix = "bpat.v1."
	// 常量分隔 join/report 两个用途，防止同一静态密钥下跨用途复用令牌。
	agentTokenPurposeJoin   = "join"
	agentTokenPurposeReport = "report"
)

// deriveAgentToken 由部署期静态密钥按用途与 Agent 标识派生稳定令牌。
// 轮换静态密钥会同时吊销全部节点令牌；同一节点的重复安装得到同一令牌。
func deriveAgentToken(secret, purpose, agentID string) string {
	if secret == "" || agentID == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(agentTokenPrefix + purpose + "\x00" + agentID))
	return agentTokenPrefix + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// validAgentToken 校验按 Agent 派生令牌；秘密或 Agent 为空时一律拒绝。
func validAgentToken(secret, purpose, agentID, token string) bool {
	expected := deriveAgentToken(secret, purpose, agentID)
	if expected == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1
}

var safeInstallNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func (a *Router) AgentInstallScript(ctx *fiber.Ctx) error {
	if !a.config.AgentInstall.Enable {
		return fiber.ErrNotFound
	}

	node := ctx.Query("node")
	if node == "" {
		return fiber.NewError(http.StatusBadRequest, "missing node")
	}
	if !isSafeInstallName(node) {
		return fiber.NewError(http.StatusBadRequest, "invalid node")
	}

	baseURL := a.config.AgentInstall.PublicBaseURL
	if baseURL == "" {
		baseURL = requestBaseURL(ctx)
	}

	ctx.Type("sh")
	return ctx.Status(http.StatusOK).SendString(buildAgentInstallScript(baseURL, node, a.config.Control.TLS.Enable))
}

func (a *Router) AgentInstallPackage(ctx *fiber.Ctx) error {
	// 新安装脚本在 package URL 上携带 node，使绑定节点的短时令牌不能跨节点
	// 下载；旧脚本不带 node 时仅兼容未绑定令牌（scoped token 会被拒绝）。
	if err := a.verifyAgentInstallToken(ctx, ctx.Query("node")); err != nil {
		return err
	}

	arch := ctx.Query("arch", "amd64")
	if arch != "amd64" && arch != "arm64" {
		return fiber.NewError(http.StatusBadRequest, "unsupported arch")
	}

	packagePath, err := safeJoin(a.agentInstallPackageDir(), arch, colliaBinaryName)
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	if _, err := os.Stat(packagePath); err != nil {
		return fiber.NewError(http.StatusNotFound, "collia binary not found")
	}
	return ctx.Status(http.StatusOK).Download(packagePath, colliaBinaryName)
}

func (a *Router) AgentInstallConfig(ctx *fiber.Ctx) error {
	node := ctx.Query("node")
	if node == "" || !isSafeInstallName(node) {
		return fiber.NewError(http.StatusBadRequest, "invalid node")
	}
	if err := a.verifyAgentInstallToken(ctx, node); err != nil {
		return err
	}

	ctx.Type("yaml")
	return ctx.Status(http.StatusOK).SendString(a.buildColliaConfig(node))
}

func (a *Router) AgentInstallCerts(ctx *fiber.Ctx) error {
	node := ctx.Query("node")
	if node == "" || !isSafeInstallName(node) {
		return fiber.NewError(http.StatusBadRequest, "invalid node")
	}
	if err := a.verifyAgentInstallToken(ctx, node); err != nil {
		return err
	}

	if a.certManager != nil && a.config.AgentInstall.TLSEnable {
		certsPath, err := a.certManager.GenerateAgentCertPackage(node)
		if err != nil {
			return fiber.NewError(http.StatusInternalServerError, err.Error())
		}
		return ctx.Status(http.StatusOK).Download(certsPath, node+"-certs.tar.gz")
	}

	certsPath, err := safeJoin(a.agentInstallPackageDir(), "certs", node+".tar.gz")
	if err != nil {
		return fiber.NewError(http.StatusBadRequest, err.Error())
	}
	if _, err := os.Stat(certsPath); err != nil {
		return fiber.NewError(http.StatusNotFound, "collia cert package not found")
	}
	return ctx.Status(http.StatusOK).Download(certsPath, node+"-certs.tar.gz")
}

// AgentInstallCA exposes only the public control-plane CA certificate. It is
// intentionally token-free so a fresh host can bootstrap trust before it has
// the install token. The certificate is safe to publish; the matching private
// key never leaves the server cert directory.
func (a *Router) AgentInstallCA(ctx *fiber.Ctx) error {
	if !a.config.AgentInstall.Enable || !a.config.AgentInstall.TLSEnable || a.certManager == nil {
		return fiber.ErrNotFound
	}
	caPath, err := a.certManager.ControlCAPath()
	if err != nil {
		return fiber.NewError(http.StatusNotFound, err.Error())
	}
	ctx.Set("Cache-Control", "no-store")
	// 静态文件中间件会先为未命中的路径写入 404；显式设为 200，避免
	// SendFile 保留该状态码导致下载成功但响应仍是 404。
	return ctx.Status(http.StatusOK).SendFile(caPath)
}

func (a *Router) agentInstallCAFingerprint() string {
	if a.certManager == nil || !a.config.AgentInstall.TLSEnable {
		return ""
	}
	caPath, err := a.certManager.ControlCAPath()
	if err != nil {
		return ""
	}
	raw, err := os.ReadFile(caPath)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (a *Router) AgentInstallToken(ctx *fiber.Ctx) error {
	if !a.config.AgentInstall.Enable {
		return fiber.ErrNotFound
	}
	if a.config.AgentInstall.Token == "" {
		return fiber.NewError(http.StatusServiceUnavailable, "install token not configured")
	}
	node := ctx.Query("node")
	if node != "" && !isSafeInstallName(node) {
		return fiber.NewError(http.StatusBadRequest, "invalid node")
	}
	ctx.Set("Cache-Control", "no-store")
	data := fiber.Map{}
	// TokenTTL < 0 显式回退静态令牌（兼容模式）；否则签发短时令牌，
	// 默认 30 分钟，静态令牌不再直接暴露给控制台。指定 node 时令牌只能
	// 用于该节点的安装端点；不指定 node 保留旧版未绑定行为。
	if a.config.AgentInstall.TokenTTL < 0 {
		data["token"] = a.config.AgentInstall.Token
	} else {
		ttl := a.config.AgentInstall.TokenTTL
		if ttl == 0 {
			ttl = defaultInstallTokenTTLSeconds
		}
		token, expiresAt, err := issueEphemeralInstallToken(a.config.AgentInstall.Token, ttl, node, time.Now())
		if err != nil {
			return fiber.NewError(http.StatusServiceUnavailable, "issue install token failed")
		}
		data["token"] = token
		data["expires_at"] = expiresAt
		if node != "" {
			data["node"] = node
		}
	}
	if fingerprint := a.agentInstallCAFingerprint(); fingerprint != "" {
		data["ca_fingerprint"] = fingerprint
	}
	return fiberx.Success(ctx, data)
}

// verifyAgentInstallToken 校验安装端点令牌。node 为端点声明的目标节点；
// 绑定 node 的短时令牌只能用于同一节点，未绑定令牌与静态令牌保持兼容。
func (a *Router) verifyAgentInstallToken(ctx *fiber.Ctx, node string) error {
	if !a.config.AgentInstall.Enable {
		return fiber.ErrNotFound
	}
	if a.config.AgentInstall.Token == "" {
		return fiber.NewError(http.StatusForbidden, "agent install token is not configured")
	}
	token := ctx.Get("X-Install-Token")
	if token == "" {
		token = strings.TrimPrefix(ctx.Get("Authorization"), "Bearer ")
	}
	if token == "" {
		return fiber.NewError(http.StatusUnauthorized, "invalid install token")
	}
	// 短时令牌（过期 + HMAC 常量时间 + 可选 node 绑定）或静态令牌。
	if scopedNode, scoped, ok := verifyEphemeralInstallToken(a.config.AgentInstall.Token, token, time.Now()); ok {
		if scoped && scopedNode != node {
			return fiber.NewError(http.StatusUnauthorized, "invalid install token")
		}
		return nil
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.config.AgentInstall.Token)) != 1 {
		return fiber.NewError(http.StatusUnauthorized, "invalid install token")
	}
	return nil
}

func (a *Router) buildColliaConfig(node string) string {
	reportURL := ""
	controlServer := "127.0.0.1:17000"
	agentTLSEnable := a.config.Control.TLS.Enable
	controlPort := a.config.AgentInstall.ControlPort
	if controlPort == 0 {
		controlPort = 17000
	}
	if socket := strings.TrimSpace(a.config.AgentInstall.ControlSocket); socket != "" {
		// 单机部署：Agent 经宿主侧 Unix Socket 接入，本机链路无需 mTLS。
		controlServer = "unix://" + socket
		agentTLSEnable = false
	} else if a.config.AgentInstall.PublicBaseURL != "" {
		controlServer = extractHost(a.config.AgentInstall.PublicBaseURL) + ":" + strconv.Itoa(controlPort)
	}
	if a.config.AgentInstall.PublicBaseURL != "" {
		reportURL = a.config.AgentInstall.PublicBaseURL + "/api/v1/host/report"
	}
	joinToken := deriveAgentToken(controlJoinToken(a.config), agentTokenPurposeJoin, node)
	reportToken := deriveAgentToken(a.config.AgentInstall.Token, agentTokenPurposeReport, node)

	upgradeKeyLine := ""
	if keys := splitPublicKeys(a.config.AgentUpdate.PublicKey); len(keys) == 1 {
		upgradeKeyLine = fmt.Sprintf("  upgrade_public_key: %q\n", keys[0])
	} else if len(keys) > 1 {
		var b strings.Builder
		b.WriteString("  upgrade_public_keys:\n")
		for _, key := range keys {
			fmt.Fprintf(&b, "    - %q\n", key)
		}
		upgradeKeyLine = b.String()
	}

	return fmt.Sprintf(`control:
  server: %s
  agent_id: %s
  join_token: "%s"
%s  tls:
    enable: %t
    cert_dir: %s
    server_name: beacon/collia
log:
  output: /data/beacon/logs/collia/collia.log
  level: info
  rotation: 1
  max_age: 7
task:
  interval: 30
  max_age: 1
  # disk.devices 与 ethernet.names 留空，由 collia install 的 preflight
  # 在目标主机上探测真实块设备/网卡后自动回写（取代硬编码 vda2/eth0）。
  disk:
    devices: []
  ethernet:
    names: []
  report:
    url: "%s"
    token: "%s"
    agent_id: %s
db:
  dbtype: sqlite
  dbname: /data/beacon/collia/storage/collia
variables:
  image_tag: latest
  host_prefix: /data/beacon
  container_prefix: /
  node: %s
`, controlServer, node, joinToken, upgradeKeyLine, agentTLSEnable, a.config.AgentInstall.CertDir, reportURL, reportToken, node, node)
}

func (a *Router) agentInstallPackageDir() string {
	if a.config.AgentInstall.PackageDir != "" {
		return a.config.AgentInstall.PackageDir
	}
	return defaultAgentInstallPackageDir
}

func requestBaseURL(ctx *fiber.Ctx) string {
	scheme := ctx.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = ctx.Protocol()
	}
	host := ctx.Get("Host")
	if host == "" {
		host = ctx.Hostname()
	}
	return strings.TrimRight(scheme+"://"+host, "/")
}

func buildAgentInstallScript(baseURL string, node string, tlsEnable bool) string {
	certInstall := ""
	if tlsEnable {
		certInstall = `
mkdir -p /etc/collia/certs
download "$BASE_URL/api/v1/host/install/certs?node=$NODE" "$WORKDIR/certs.tar.gz"
tar -xzf "$WORKDIR/certs.tar.gz" -C /etc/collia/certs
`
	}
	return fmt.Sprintf(`#!/bin/sh
set -eu
umask 077

BASE_URL=%s
NODE=%s
TOKEN=""
CA_FILE=""

while [ "$#" -gt 0 ]; do
  case "$1" in
    --token=*) TOKEN="${1#*=}" ;;
    --token) shift; TOKEN="${1:-}" ;;
    --ca-file=*) CA_FILE="${1#*=}" ;;
    --ca-file) shift; CA_FILE="${1:-}" ;;
    *) echo "unknown argument: $1" >&2; exit 1 ;;
  esac
  shift
done

if [ -z "$TOKEN" ]; then
  echo "missing --token" >&2
  exit 1
fi

if [ -n "$CA_FILE" ] && [ ! -r "$CA_FILE" ]; then
  echo "CA file is not readable: $CA_FILE" >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "unsupported arch: $(uname -m)" >&2; exit 1 ;;
esac

WORKDIR="$(mktemp -d /tmp/collia-install.XXXXXX)"
cleanup() {
  rm -rf "$WORKDIR"
}
trap cleanup EXIT

download() {
  attempt=1
  while [ "$attempt" -le 3 ]; do
    # --ca-file 是显式信任锚：先用它验证，避免先以系统信任库发起
    # 携带安装令牌的请求；自签部署也不会先打印一条误导性的 SSL 错误。
    if [ -n "$CA_FILE" ] && curl -fsSL --cacert "$CA_FILE" -H "X-Install-Token: $TOKEN" "$1" -o "$2" 2>/dev/null; then
      return 0
    fi
    if curl -fsSL -H "X-Install-Token: $TOKEN" "$1" -o "$2" 2>/dev/null; then
      return 0
    fi
    if [ "$attempt" -lt 3 ]; then
      echo "下载中断，2 秒后重试（第 $attempt 次）：$1" >&2
      sleep 2
    fi
    attempt=$((attempt + 1))
  done
  echo "下载失败：$1" >&2
  echo "  若服务端使用自签证书，请通过 --ca-file 指定控制 CA，或先把 CA 导入系统信任库" >&2
  echo "  （/usr/local/share/ca-certificates/<ca>.crt，然后 update-ca-certificates）" >&2
  exit 1
}

mkdir -p /etc/collia /data/beacon/collia/storage /data/beacon/logs/collia /usr/sbin

download "$BASE_URL/api/v1/host/install/package?arch=$ARCH&node=$NODE" "$WORKDIR/collia"
download "$BASE_URL/api/v1/host/install/config?node=$NODE" "$WORKDIR/config.yml"
%s

install -m 0755 "$WORKDIR/collia" /usr/sbin/collia
install -m 0600 "$WORKDIR/config.yml" /etc/collia/config.yml

# 无 systemd 的环境（容器 / 微虚机）无法把探针注册为系统服务，
# 提前给出可定位指引，避免后面只看到 [FAILED] 而无从下手。
# 判定依据是 systemd 运行时目录是否存在：有 systemctl 命令但无 /run/systemd/system
# 同样意味着没有可用的 systemd。
if [ ! -d /run/systemd/system ]; then
  echo "提示：未检测到 systemd，探针无法注册为系统服务。" >&2
  echo "  若本机没有其它服务管理器，可改用前台常驻：" >&2
  echo "  setsid nohup collia run >/var/log/collia.log 2>&1 &" >&2
fi

collia install || true
# 升级场景先停旧实例。collia status 在服务未注册/已停止时同样返回 0，
# 不能作为判据；stop 未运行时返回非 0 并打印 [FAILED]，这里一律忽略。
collia stop >/dev/null 2>&1 || true
if ! collia start; then
  echo "探针启动失败：当前系统缺少可用的服务管理器（例如 systemd）。" >&2
  echo "  可改用前台常驻：setsid nohup collia run >/var/log/collia.log 2>&1 &" >&2
  exit 1
fi

echo "collia installed and started, reverse tunnel -> $BASE_URL"
`, shellQuote(baseURL), shellQuote(node), certInstall)
}

func isSafeInstallName(s string) bool {
	return safeInstallNamePattern.MatchString(s)
}

// splitPublicKeys 把 Server 配置的公钥串拆成列表：支持逗号/分号/空白分隔，
// 供轮换重叠窗口同时下发旧钥与新钥（单键时仍写单行字段保持兼容）。
func splitPublicKeys(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
}

func safeJoin(base string, elems ...string) (string, error) {
	if base == "" {
		return "", fmt.Errorf("empty base dir")
	}
	cleanBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	parts := append([]string{cleanBase}, elems...)
	joined := filepath.Clean(filepath.Join(parts...))
	rel, err := filepath.Rel(cleanBase, joined)
	if err != nil {
		return "", err
	}
	if rel == "." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return "", fmt.Errorf("path escapes base dir")
	}
	return joined, nil
}

// extractHost extracts the host portion from a URL (e.g., "http://example.com:8000" -> "example.com").
func extractHost(rawURL string) string {
	if rawURL == "" {
		return "127.0.0.1"
	}
	// Strip protocol prefix
	clean := rawURL
	for _, prefix := range []string{"https://", "http://"} {
		if strings.HasPrefix(clean, prefix) {
			clean = strings.TrimPrefix(clean, prefix)
			break
		}
	}
	// Strip port and path
	if idx := strings.Index(clean, ":"); idx > 0 {
		clean = clean[:idx]
	} else if idx := strings.Index(clean, "/"); idx > 0 {
		clean = clean[:idx]
	}
	return clean
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
