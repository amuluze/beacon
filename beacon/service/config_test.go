package service

import (
	"beacon/pkg/edition"
	"beacon/service/model"
	"common/database"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// writeConfig 写入一个最小可用的临时 toml 配置，供 NewConfig 加载。
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

// TestNewConfig_EnvOverridesSigningKey 验证 BEACON_AUTH_SIGNINGKEY 能覆盖 toml 中的弱默认值。
// viper 对 AutomaticEnv + Unmarshal 有已知坑，必须靠显式 BindEnv 才能让 Unmarshal 拾取。
func TestNewConfig_EnvOverrideSigningKey(t *testing.T) {
	const toml = `
[Auth]
Enable = true
SigningMethod = "HS512"
SigningKey = ""
Expired = 7200
RefreshExpired = 86400
Prefix = "auth_"
`
	t.Setenv("BEACON_AUTH_SIGNINGKEY", "overridden-strong-secret-from-env")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.Auth.SigningKey != "overridden-strong-secret-from-env" {
		t.Fatalf("expected SigningKey overridden by env, got %q", cfg.Auth.SigningKey)
	}
}

func TestNewConfig_EnvOverrideAppEnv(t *testing.T) {
	const toml = `
[App]
Env = "development"
`
	t.Setenv("BEACON_APP_ENV", "production")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.App.Env != "production" {
		t.Fatalf("expected App.Env overridden by env, got %q", cfg.App.Env)
	}
}

func TestNewConfig_ReadOnlyModeEnvOverrides(t *testing.T) {
	const toml = `
[App]
Env = "production"
ReadOnly = false
NoAuth = false
`
	t.Setenv("BEACON_READ_ONLY", "true")
	t.Setenv("BEACON_NO_AUTH", "true")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if !cfg.App.ReadOnly || !cfg.App.NoAuth {
		t.Fatalf("expected read-only modes enabled, got %#v", cfg.App)
	}
}

func TestCommunityConfigRequiresSocketTransport(t *testing.T) {
	if edition.NewPolicy().Edition() != edition.Community {
		t.Skip("community transport policy is only enforced by the default build")
	}
	const toml = `
[Control]
Enable = true

[Control.TLS]
Enable = true

[AgentInstall]
Enable = true
TLSEnable = true
`
	_, err := NewConfig(writeConfig(t, toml))
	if !errors.Is(err, ErrCommunitySocketRequired) {
		t.Fatalf("NewConfig() error = %v, want ErrCommunitySocketRequired", err)
	}
}

func TestCommunityConfigRejectsControlTLS(t *testing.T) {
	if edition.NewPolicy().Edition() != edition.Community {
		t.Skip("community transport policy is only enforced by the default build")
	}
	const toml = `
[Control]
Enable = true
UnixSocket = "/app/data/control/collia.sock"

[Control.TLS]
Enable = true

[AgentInstall]
Enable = true
ControlSocket = "/data/beacon/data/control/collia.sock"
TLSEnable = true
`
	_, err := NewConfig(writeConfig(t, toml))
	if !errors.Is(err, ErrCommunityTLSNotAllowed) {
		t.Fatalf("NewConfig() error = %v, want ErrCommunityTLSNotAllowed", err)
	}
}

func TestNewConfigRejectsInsecureProductionTransport(t *testing.T) {
	const toml = `
[App]
Env = "production"

[AgentInstall]
Enable = true
PublicBaseURL = "http://beacon.example.com"
TLSEnable = true

[Control]
Enable = true

[Control.TLS]
Enable = true
`
	_, err := NewConfig(writeConfig(t, toml))
	if !errors.Is(err, ErrHTTPSPublicBaseURLRequired) {
		t.Fatalf("NewConfig() error = %v, want ErrHTTPSPublicBaseURLRequired", err)
	}
}

// TestNewConfig_EnvOverridesJoinToken 验证控制通道 JoinToken 同样可被环境变量覆盖。
func TestNewConfig_EnvOverridesJoinToken(t *testing.T) {
	const toml = `
[Control]
Enable = true
Address = "0.0.0.0:8081"
UnixSocket = "/app/data/control/collia.sock"
JoinToken = "from-file"

[AgentInstall]
ControlSocket = "/data/beacon/data/control/collia.sock"
`
	t.Setenv("BEACON_CONTROL_JOINTOKEN", "from-env")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.Control.JoinToken != "from-env" {
		t.Fatalf("expected JoinToken overridden by env, got %q", cfg.Control.JoinToken)
	}
}

// TestNewConfig_BindEnvOverrides 验证 bindEnvs 绑定的 BEACON_* 字段可经环境变量覆盖，
// 这是替代容器启动 sed 改写 config.toml 的契约。
func TestNewConfig_BindEnvOverrides(t *testing.T) {
	const toml = `
[DB]
Host = ""
Port = ""
User = ""
Password = ""
DBName = "from-file"
SSLMode = ""

[Control]
Enable = true
Address = "0.0.0.0:8081"
JoinToken = ""

[AgentInstall]
Enable = true
Token = ""
PublicBaseURL = ""
PackageDir = "/app/downloads/collia"
ControlPort = 18080
TLSEnable = true
CertDir = "/etc/collia/certs"

[AgentUpdate]
Enable = false
TargetVersion = "dev"
Timeout = 10
MaxConcurrent = 1
RetryInterval = 60
`
	t.Setenv("BEACON_DB_NAME", "/data/beacon-prod")
	t.Setenv("BEACON_CONTROL_ADDRESS", ":17000")
	t.Setenv("BEACON_CONTROL_SOCKET", "/app/data/control/collia.sock")
	t.Setenv("BEACON_AGENT_INSTALL_CONTROL_SOCKET", "/data/beacon/data/control/collia.sock")
	t.Setenv("BEACON_CONTROL_TLS_ENABLE", "false")
	t.Setenv("BEACON_AGENT_INSTALL_TLS_ENABLE", "false")
	t.Setenv("BEACON_PUBLIC_BASE_URL", "https://beacon.example.com")
	t.Setenv("BEACON_CONTROL_PORT", "17000")
	t.Setenv("BEACON_AGENT_UPDATE_ENABLE", "true")
	t.Setenv("BEACON_COLLIA_VERSION", "v3.0.6")
	t.Setenv("BEACON_AGENT_UPDATE_TIMEOUT", "300")
	t.Setenv("BEACON_AGENT_UPDATE_MAX_CONCURRENT", "2")
	t.Setenv("BEACON_AGENT_UPDATE_RETRY_INTERVAL", "1800")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.DB.DBName != "/data/beacon-prod" {
		t.Fatalf("expected DB.DBName overridden by env, got %q", cfg.DB.DBName)
	}
	if cfg.Control.Address != ":17000" {
		t.Fatalf("expected Control.Address overridden by env, got %q", cfg.Control.Address)
	}
	if cfg.AgentInstall.PublicBaseURL != "https://beacon.example.com" {
		t.Fatalf("expected AgentInstall.PublicBaseURL overridden by env, got %q", cfg.AgentInstall.PublicBaseURL)
	}
	if cfg.AgentInstall.ControlPort != 17000 {
		t.Fatalf("expected AgentInstall.ControlPort overridden by env, got %d", cfg.AgentInstall.ControlPort)
	}
	if !cfg.AgentUpdate.Enable || cfg.AgentUpdate.TargetVersion != "v3.0.6" {
		t.Fatalf("expected AgentUpdate target enabled at v3.0.6, got %#v", cfg.AgentUpdate)
	}
	if cfg.AgentUpdate.Timeout != 300 || cfg.AgentUpdate.MaxConcurrent != 2 || cfg.AgentUpdate.RetryInterval != 1800 {
		t.Fatalf("expected AgentUpdate limits overridden by env, got %#v", cfg.AgentUpdate)
	}
}

func TestNewConfig_AgentUpdateCanBeDisabledByEnv(t *testing.T) {
	const toml = `
[AgentUpdate]
Enable = true
TargetVersion = "v3.0.6"
Timeout = 300
MaxConcurrent = 2
RetryInterval = 1800
`
	t.Setenv("BEACON_AGENT_UPDATE_ENABLE", "false")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.AgentUpdate.Enable {
		t.Fatal("BEACON_AGENT_UPDATE_ENABLE=false must disable automatic updates")
	}
}

// TestResolveSigningKey_EmptyGenerates 验证非生产模式下空密钥生成非空临时密钥。
func TestResolveSigningKey_EmptyGenerates(t *testing.T) {
	k, err := resolveSigningKey("", "development")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if k == "" || k == "beacon" {
		t.Fatalf("expected generated non-weak key, got %q", k)
	}
}

// TestResolveSigningKey_WeakDefaultPreserved 验证非生产模式下弱默认值保留（仅告警，不破坏现有部署）。
func TestResolveSigningKey_WeakDefaultPreserved(t *testing.T) {
	got, err := resolveSigningKey("beacon", "development")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "beacon" {
		t.Fatalf("expected weak default preserved, got %q", got)
	}
}

// TestResolveSigningKey_CustomPreserved 验证用户自定义强密钥原样保留。
func TestResolveSigningKey_CustomPreserved(t *testing.T) {
	const custom = "a-very-long-random-production-secret-12345"
	got, err := resolveSigningKey(custom, "development")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != custom {
		t.Fatalf("expected custom key preserved, got %q", got)
	}
}

// TestResolveSigningKey_ProductionRejectsInsecure 验证生产模式下空/弱/短密钥一律拒绝。
func TestResolveSigningKey_ProductionRejectsInsecure(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{"empty", "", true},
		{"weak default", "beacon", true},
		{"weak current default", "beacon", true},
		{"too short", "short", true},
		{"strong", "a-very-long-random-production-secret-12345", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveSigningKey(tc.key, "production")
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for %q in production, got nil", tc.key)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for strong key in production: %v", err)
			}
		})
	}
}

// TestResolveControlToken_ProductionRejectsInsecure 验证控制通道 JoinToken 在生产模式下
// 空/弱默认/过短一律拒绝，强 token 通过。
func TestResolveControlToken_ProductionRejectsInsecure(t *testing.T) {
	cases := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"empty", "", true},
		{"weak change-me", "change-me", true},
		{"weak change-me-please", "change-me-please", true},
		{"weak token", "token", true},
		{"too short", "short-token", true},
		{"strong", "a-strong-random-join-token-12345", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveControlToken(tc.token, "production")
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for %q in production, got nil", tc.token)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for strong token in production: %v", err)
			}
		})
	}
}

// TestResolveControlToken_NonProductionPreserves 验证非生产模式下空/弱默认保留（仅告警）。
func TestResolveControlToken_NonProductionPreserves(t *testing.T) {
	cases := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"weak default", "change-me"},
		{"custom", "my-dev-token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveControlToken(tc.token, "development")
			if err != nil {
				t.Fatalf("unexpected error in development: %v", err)
			}
			if got != tc.token {
				t.Fatalf("expected %q preserved, got %q", tc.token, got)
			}
		})
	}
}

// TestResolveInstallToken_ProductionRejectsInsecure 验证 installToken 在生产模式下
// 空/弱默认/过短一律拒绝，强 token 通过。
func TestResolveInstallToken_ProductionRejectsInsecure(t *testing.T) {
	cases := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"empty", "", true},
		{"weak change-me", "change-me", true},
		{"weak beacon", "beacon", true},
		{"too short", "short-token", true},
		{"strong", "a-strong-random-install-token-12345", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveInstallToken(tc.token, "production")
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for %q in production, got nil", tc.token)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for strong token in production: %v", err)
			}
		})
	}
}

// TestResolveInstallToken_NonProductionPreserves 验证非生产模式下空/弱默认保留（仅告警）。
func TestResolveInstallToken_NonProductionPreserves(t *testing.T) {
	got, err := resolveInstallToken("change-me", "development")
	if err != nil {
		t.Fatalf("unexpected error in development: %v", err)
	}
	if got != "change-me" {
		t.Fatalf("expected weak default preserved, got %q", got)
	}
}

func TestDatabaseInitializationSkipsNonSQLiteDrivers(t *testing.T) {
	// A nil connection would panic on any Exec: non-SQLite initialization must
	// issue no PRAGMA and must not touch SQLite file permissions.
	for _, kind := range []string{"postgres", "mysql", "POSTGRES"} {
		if err := initializeDatabase(nil, kind, "unused"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDatabaseInitializationKeepsSQLitePragmas(t *testing.T) {
	for _, kind := range []string{"sqlite", ""} {
		name := filepath.Join(t.TempDir(), "beacon")
		db, err := database.NewDB(database.WithDBName(name))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if err := initializeDatabase(db, kind, name); err != nil {
			t.Fatal(err)
		}
		var journal string
		if err := db.Raw("PRAGMA journal_mode").Scan(&journal).Error; err != nil {
			t.Fatal(err)
		}
		if journal != "wal" {
			t.Fatalf("journal mode = %s", journal)
		}
		for query, want := range map[string]int{"PRAGMA auto_vacuum": 2, "PRAGMA synchronous": 1} {
			var got int
			if err := db.Raw(query).Scan(&got).Error; err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("%s = %d, want %d", query, got, want)
			}
		}
		info, err := os.Stat(name + ".db")
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatal("sqlite owner-only permissions lost")
		}
	}
}

// Opt-in integration against a disposable PostgreSQL instance. No production
// address is accepted by this test; the caller supplies a loopback mapped port.
func TestNewDBPostgresIntegration(t *testing.T) {
	port := os.Getenv("BEACON_TEST_POSTGRES_PORT")
	if port == "" {
		t.Skip("set BEACON_TEST_POSTGRES_PORT for disposable PostgreSQL integration")
	}
	config := &Config{
		Gorm: Gorm{DBType: "postgres", EnableAutoMigrate: true, MaxOpenConns: 2, MaxIdleConns: 1},
		DB:   DB{Host: "127.0.0.1", Port: port, User: "beacon_contract", Password: os.Getenv("BEACON_TEST_POSTGRES_PASSWORD"), DBName: "beacon_contract", SSLMode: "disable"},
	}
	db, err := NewDB(config, model.NewModels())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if db.Dialector.Name() != "postgres" {
		t.Fatal("unexpected database driver")
	}
	if !db.Migrator().HasTable(&model.Agent{}) {
		t.Fatal("PostgreSQL AutoMigrate did not create Agent table")
	}
	var one int
	if err := db.Raw("SELECT 1").Scan(&one).Error; err != nil || one != 1 {
		t.Fatal("PostgreSQL query failed")
	}
	// The disposable instance uses ssl=off. Requiring TLS must fail, not fall back
	// to plaintext (also proves Beacon passes SSLMode through to the driver).
	config.DB.SSLMode = "require"
	rejected, err := NewDB(config, model.NewModels())
	if rejected != nil {
		rejected.Close()
	}
	if err == nil {
		t.Fatal("TLS requirement was ignored for a plaintext server")
	}
}

func TestNewDBPostgresTLSIntegration(t *testing.T) {
	port := os.Getenv("BEACON_TEST_POSTGRES_PORT")
	root := os.Getenv("BEACON_TEST_POSTGRES_ROOT_CERT")
	if port == "" || root == "" {
		t.Skip("requires disposable TLS PostgreSQL and its test root certificate")
	}
	t.Setenv("PGSSLROOTCERT", root)
	for _, mode := range []string{"require", "verify-full"} {
		t.Run(mode, func(t *testing.T) {
			config := &Config{Gorm: Gorm{DBType: "postgres", MaxOpenConns: 1, MaxIdleConns: 1}, DB: DB{Host: "127.0.0.1", Port: port, User: "beacon_contract", Password: os.Getenv("BEACON_TEST_POSTGRES_PASSWORD"), DBName: "beacon_contract", SSLMode: mode}}
			db, err := NewDB(config, model.NewModels())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var encrypted bool
			if err := db.Raw("SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()").Scan(&encrypted).Error; err != nil {
				t.Fatal(err)
			}
			if !encrypted {
				t.Fatal("PostgreSQL connection is not encrypted")
			}
		})
	}
	// A valid but unrelated trust root must fail verify-full.
	if other := os.Getenv("BEACON_TEST_POSTGRES_WRONG_ROOT_CERT"); other != "" {
		t.Setenv("PGSSLROOTCERT", other)
		config := &Config{Gorm: Gorm{DBType: "postgres", MaxOpenConns: 1}, DB: DB{Host: "127.0.0.1", Port: port, User: "beacon_contract", Password: os.Getenv("BEACON_TEST_POSTGRES_PASSWORD"), DBName: "beacon_contract", SSLMode: "verify-full"}}
		db, err := NewDB(config, model.NewModels())
		if db != nil {
			db.Close()
		}
		if err == nil {
			t.Fatal("verify-full accepted an unrelated trust root")
		}
	}
}

// TestNewConfig_ControlUnixSocketEnv 验证单机模式的环境变量覆盖：
// 监听路径、下发路径与两个 TLS 开关均可由 BEACON_* 注入。
func TestNewConfig_ControlUnixSocketEnv(t *testing.T) {
	const toml = `
[Control]
Enable = true
Address = ":17000"
JoinToken = "join-token-value"

[Control.TLS]
Enable = true

[AgentInstall]
Enable = true
Token = "install-token"
TLSEnable = true
`
	t.Setenv("BEACON_CONTROL_SOCKET", "/app/data/control/collia.sock")
	t.Setenv("BEACON_AGENT_INSTALL_CONTROL_SOCKET", "/data/beacon/data/control/collia.sock")
	t.Setenv("BEACON_CONTROL_TLS_ENABLE", "false")
	t.Setenv("BEACON_AGENT_INSTALL_TLS_ENABLE", "false")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.Control.UnixSocket != "/app/data/control/collia.sock" {
		t.Fatalf("Control.UnixSocket = %q", cfg.Control.UnixSocket)
	}
	if cfg.AgentInstall.ControlSocket != "/data/beacon/data/control/collia.sock" {
		t.Fatalf("AgentInstall.ControlSocket = %q", cfg.AgentInstall.ControlSocket)
	}
	if cfg.Control.TLS.Enable || cfg.AgentInstall.TLSEnable {
		t.Fatalf("TLS env overrides not applied: control=%v agent=%v", cfg.Control.TLS.Enable, cfg.AgentInstall.TLSEnable)
	}
}

// TestValidateTransportSecurityAllowsUnixSocketInProduction 验证单机模式
// 生产环境可用 UDS 替代 mTLS；切回 TCP 后仍强制 TLS 与 Agent 证书。
func TestValidateTransportSecurityAllowsUnixSocketInProduction(t *testing.T) {
	config := &Config{
		App:          App{Env: productionEnv},
		Control:      Control{Enable: true, UnixSocket: "/app/data/control/collia.sock", TLS: ControlTLS{Enable: false}},
		AgentInstall: AgentInstall{Enable: true, PublicBaseURL: "https://beacon.example.com", ControlSocket: "/data/beacon/data/control/collia.sock", TLSEnable: false},
	}
	if err := validateTransportSecurity(config); err != nil {
		t.Fatalf("unix socket mode must be allowed in production: %v", err)
	}

	config.Control.UnixSocket = ""
	config.AgentInstall.ControlSocket = ""
	if err := validateTransportSecurity(config); !errors.Is(err, ErrControlTLSRequired) {
		t.Fatalf("tcp mode must still require control TLS, got %v", err)
	}
	config.Control.TLS.Enable = true
	if err := validateTransportSecurity(config); !errors.Is(err, ErrAgentTLSRequired) {
		t.Fatalf("tcp mode must still require agent certificates, got %v", err)
	}
}

// TestValidateTransportSecurityRejectsUnpairedUnixSocket 验证 socket 模式
// 必须同时配置监听路径与下发路径，避免服务端/Agent 目标错位。
func TestValidateTransportSecurityRejectsUnpairedUnixSocket(t *testing.T) {
	onlyListen := &Config{Control: Control{UnixSocket: "/app/data/control/collia.sock"}}
	if err := validateTransportSecurity(onlyListen); !errors.Is(err, ErrControlSocketMismatch) {
		t.Fatalf("listen-only config error = %v, want ErrControlSocketMismatch", err)
	}
	onlyAdvertised := &Config{AgentInstall: AgentInstall{ControlSocket: "/data/beacon/data/control/collia.sock"}}
	if err := validateTransportSecurity(onlyAdvertised); !errors.Is(err, ErrControlSocketMismatch) {
		t.Fatalf("advertised-only config error = %v, want ErrControlSocketMismatch", err)
	}
	paired := &Config{
		Control:      Control{UnixSocket: "/app/data/control/collia.sock"},
		AgentInstall: AgentInstall{ControlSocket: "/data/beacon/data/control/collia.sock"},
	}
	if err := validateTransportSecurity(paired); err != nil {
		t.Fatalf("paired socket config rejected: %v", err)
	}
}

// TestNewConfigValidatesAgentUpdatePublicKey 验证格式错误的发布公钥在启动期
// 即被拒绝，而不是写进 Agent 安装配置后才导致 Agent 启动失败。
func TestNewConfigValidatesAgentUpdatePublicKey(t *testing.T) {
	const invalid = `
[AgentUpdate]
PublicKey = "not-base64!!!"
`
	if _, err := NewConfig(writeConfig(t, invalid)); err == nil {
		t.Fatal("invalid AgentUpdate.PublicKey must fail startup")
	}

	// 32 字节零值公钥的合法 base64；只验证格式，不验证签名有效性。
	const valid = `
[AgentUpdate]
PublicKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
`
	if _, err := NewConfig(writeConfig(t, valid)); err != nil {
		t.Fatalf("valid AgentUpdate.PublicKey rejected: %v", err)
	}
}

// TestNewConfig_CORSOverrides 验证 CORS 可经环境变量启用并配置白名单：
// compose 部署无需重建镜像即可放行跨域访问。
func TestNewConfig_CORSOverrides(t *testing.T) {
	const toml = `
[App]
Env = "development"
`
	t.Setenv("BEACON_CORS_ENABLE", "true")
	t.Setenv("BEACON_CORS_ALLOW_ORIGINS", "https://a.example.com, https://b.example.com")

	cfg, err := NewConfig(writeConfig(t, toml))
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if !cfg.CORS.Enable {
		t.Fatal("expected CORS.Enable=true from env")
	}
	if len(cfg.CORS.AllowOrigins) != 2 ||
		cfg.CORS.AllowOrigins[0] != "https://a.example.com" ||
		cfg.CORS.AllowOrigins[1] != "https://b.example.com" {
		t.Fatalf("CORS.AllowOrigins = %v, want two trimmed origins", cfg.CORS.AllowOrigins)
	}
}
