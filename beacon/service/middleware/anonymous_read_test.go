package middleware

import (
	"net/http/httptest"
	"testing"

	"beacon/pkg/contextx"

	"github.com/gofiber/fiber/v2"
)

func newAnonymousReadApp() *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if userID := c.Get("X-Test-User"); userID != "" {
			c.SetUserContext(contextx.NewUserID(c.UserContext(), userID))
		}
		return c.Next()
	})
	app.Use(AnonymousReadAccessGuard())
	for _, path := range []string{
		"/api/v1/host/file_search",
		"/api/v1/host/file_download",
		"/api/v1/user/user_query",
		"/api/v1/audit/query",
		"/api/v1/dingtalk/query",
		"/api/v1/alarm/alarm_query",
		"/api/v1/host/host_info",
		"/api/v1/container/containers",
	} {
		app.Get(path, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	}
	app.Post("/api/v1/host/file_download", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Post("/api/v1/user/user_create", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	return app
}

func TestAnonymousReadGuardRejectsSensitiveReads(t *testing.T) {
	app := newAnonymousReadApp()
	for _, path := range []string{
		"/api/v1/host/file_search",
		"/api/v1/user/user_query",
		"/api/v1/audit/query",
		"/api/v1/dingtalk/query",
		"/api/v1/alarm/alarm_query",
	} {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Fatalf("anonymous %s status = %d, want 401", path, resp.StatusCode)
		}
	}

	// file_download 是只读白名单中的 POST，匿名必须被拒绝；其他写请求保持
	// 由 ReadOnlyMiddleware 返回 403 的既有语义，不在本中间件拦截。
	for _, tc := range []struct {
		method string
		path   string
		want   int
	}{
		{fiber.MethodPost, "/api/v1/host/file_download", fiber.StatusUnauthorized},
		{fiber.MethodPost, "/api/v1/user/user_create", fiber.StatusOK},
	} {
		resp, err := app.Test(httptest.NewRequest(tc.method, tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, resp.StatusCode, tc.want)
		}
	}
}

func TestAnonymousReadGuardAllowsMonitoringAndAuthenticatedReads(t *testing.T) {
	app := newAnonymousReadApp()

	for _, path := range []string{"/api/v1/host/host_info", "/api/v1/container/containers"} {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("anonymous %s status = %d, want 200", path, resp.StatusCode)
		}
	}

	req := httptest.NewRequest(fiber.MethodGet, "/api/v1/user/user_query", nil)
	req.Header.Set("X-Test-User", "admin")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("authenticated user_query status = %d, want 200", resp.StatusCode)
	}
}
