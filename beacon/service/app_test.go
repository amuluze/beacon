package service

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ipRouter 暴露 c.IP()，用于验证反向代理下的真实客户端地址。
type ipRouter struct{}

func (ipRouter) Register(app *fiber.App) error {
	app.Get("/client-ip", func(c *fiber.Ctx) error { return c.SendString(c.IP()) })
	return nil
}

// noopRouter 是测试用的最小 IRouter，不注册任何路由，
// 仅用于验证 NewFiberApp 的中间件挂载（如 pprof gate）。
type noopRouter struct{}

func (noopRouter) Register(app *fiber.App) error { return nil }

// TestFiberTrustsOnlyBundledProxyForRealIP 验证只信任回环代理并读取 nginx
// 覆写后的 X-Real-IP；否则所有请求的 c.IP() 都会退化为 127.0.0.1，
// 登录限流与按 IP 审计失去区分度。
func TestFiberTrustsOnlyBundledProxyForRealIP(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "development"}}, ipRouter{})
	defer func() { _ = app.Shutdown() }()

	cfg := app.Config()
	if cfg.ProxyHeader != "X-Real-IP" {
		t.Fatalf("ProxyHeader = %q, want X-Real-IP", cfg.ProxyHeader)
	}
	if !cfg.EnableTrustedProxyCheck || !cfg.EnableIPValidation {
		t.Fatalf("trusted proxy/IP validation 未启用: %+v", cfg)
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[0] != "127.0.0.1" || cfg.TrustedProxies[1] != "::1" {
		t.Fatalf("TrustedProxies = %#v, want loopback only", cfg.TrustedProxies)
	}
}

// TestFiberRestoresClientIPFromRealIPHeader 使用真实回环监听验证：来自
// 受信 nginx（127.0.0.1）的 X-Real-IP 会替换 TCP 对端地址。
func TestFiberRestoresClientIPFromRealIPHeader(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "development"}}, ipRouter{})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- app.Listener(listener) }()
	t.Cleanup(func() {
		if err := app.Shutdown(); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		if err := <-serveErr; err != nil {
			t.Errorf("listener: %v", err)
		}
	})

	req, err := http.NewRequest(http.MethodGet, "http://"+listener.Addr().String()+"/client-ip", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Real-IP", "203.0.113.10")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got := strings.TrimSpace(string(body)); got != "203.0.113.10" {
		t.Fatalf("client IP = %q, want 203.0.113.10", got)
	}
}

// TestPprofDisabledInProduction 验证生产模式下 /debug/pprof 不被挂载（404），
// 防止运行时内存/goroutine 信息无鉴权泄漏或被用于 DoS。
func TestPprofDisabledInProduction(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "production"}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	req := httptest.NewRequest("GET", "/debug/pprof/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("production: /debug/pprof/ status = %d, want 404 (pprof must be disabled)", resp.StatusCode)
	}
}

func TestProductionRejectsNonHTTPSRequests(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "production"}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	resp, err := app.Test(httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusUpgradeRequired {
		t.Fatalf("HTTP status = %d, want 426", resp.StatusCode)
	}
}

func TestProductionAddsBrowserSecurityHeaders(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "production"}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	for header, want := range map[string]string{
		"Content-Security-Policy":   "default-src 'self'",
		"Strict-Transport-Security": "max-age=31536000",
		"X-Frame-Options":           "DENY",
		"X-Content-Type-Options":    "nosniff",
		"Referrer-Policy":           "no-referrer",
		"Permissions-Policy":        "camera=()",
	} {
		if got := resp.Header.Get(header); !strings.Contains(got, want) {
			t.Fatalf("%s = %q, want substring %q", header, got, want)
		}
	}
}

// TestPprofEnabledInDevelopment 验证非生产模式 /debug/pprof 被挂载（非 404）。
func TestPprofEnabledInDevelopment(t *testing.T) {
	app := NewFiberApp(&Config{App: App{Env: "development"}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	resp, err := app.Test(httptest.NewRequest("GET", "/debug/pprof/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	// pprof index 返回 200；只要不是 404 即说明已挂载。
	if resp.StatusCode == fiber.StatusNotFound {
		t.Fatal("development: /debug/pprof/ returned 404, expected pprof to be mounted")
	}
}

func TestPprofDisabledWhenEnvironmentIsUnset(t *testing.T) {
	app := NewFiberApp(&Config{}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	resp, err := app.Test(httptest.NewRequest("GET", "/debug/pprof/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("unset env: /debug/pprof/ status = %d, want 404", resp.StatusCode)
	}
}

// TestFiberTimeoutsApplyDefaults 验证配置缺值时 NewFiberApp 兜底应用默认超时，
// 防止慢速/半开连接无限占用内存。
func TestFiberTimeoutsApplyDefaults(t *testing.T) {
	app := NewFiberApp(&Config{}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	server := app.Server()
	if server.ReadTimeout != defaultReadTimeout {
		t.Fatalf("ReadTimeout = %v, want default %v", server.ReadTimeout, defaultReadTimeout)
	}
	if server.WriteTimeout != defaultWriteTimeout {
		t.Fatalf("WriteTimeout = %v, want default %v", server.WriteTimeout, defaultWriteTimeout)
	}
	if server.IdleTimeout != defaultIdleTimeout {
		t.Fatalf("IdleTimeout = %v, want default %v", server.IdleTimeout, defaultIdleTimeout)
	}
}

// TestFiberTimeoutsRespectConfig 验证显式配置值覆盖默认。
func TestFiberTimeoutsRespectConfig(t *testing.T) {
	app := NewFiberApp(&Config{
		Fiber: Fiber{ReadTimeout: 5, WriteTimeout: 8, IdleTimeout: 60},
	}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	server := app.Server()
	if server.ReadTimeout != 5*time.Second {
		t.Fatalf("ReadTimeout = %v, want 5s", server.ReadTimeout)
	}
	if server.WriteTimeout != 8*time.Second {
		t.Fatalf("WriteTimeout = %v, want 8s", server.WriteTimeout)
	}
	if server.IdleTimeout != 60*time.Second {
		t.Fatalf("IdleTimeout = %v, want 60s", server.IdleTimeout)
	}
}

// TestFiberBodyLimitReduced 验证 BodyLimit 从历史的 1GB 降到合理上限，
// 避免单个异常请求耗尽容器内存。
func TestFiberBodyLimitReduced(t *testing.T) {
	app := NewFiberApp(&Config{}, noopRouter{})
	defer func() { _ = app.Shutdown() }()

	server := app.Server()
	if server.MaxRequestBodySize >= 1000*1024*1024 {
		t.Fatalf("MaxRequestBodySize = %d, must be below 1GB", server.MaxRequestBodySize)
	}
	if server.MaxRequestBodySize != defaultBodyLimit {
		t.Fatalf("MaxRequestBodySize = %d, want %d", server.MaxRequestBodySize, defaultBodyLimit)
	}
}

// TestCORSRespectsEnableSwitch 验证 CORS 仅在显式开启时挂载：Enable=false 时
// 不得回退到开发域白名单并携带凭据放行跨域请求。
func TestCORSRespectsEnableSwitch(t *testing.T) {
	const devOrigin = "http://localhost:5173"

	app := NewFiberApp(&Config{App: App{Env: "development"}, CORS: CORS{Enable: false}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Origin", devOrigin)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("CORS.Enable=false must not mount CORS middleware, got Access-Control-Allow-Origin=%q", got)
	}

	app = NewFiberApp(&Config{App: App{Env: "development"}, CORS: CORS{Enable: true, AllowOrigins: []string{"https://console.example.com"}}}, noopRouter{})
	defer func() { _ = app.Shutdown() }()
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Origin", "https://console.example.com")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://console.example.com" {
		t.Fatalf("CORS.Enable=true must honor the allowlist, got %q", got)
	}
}
