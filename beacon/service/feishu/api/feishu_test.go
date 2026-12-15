package api

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"beacon/service/schema"

	"github.com/gofiber/fiber/v2"
)

type stubFeishuService struct {
	query  func(context.Context) (schema.FeishuSetting, error)
	update func(context.Context, schema.FeishuUpdateArgs) error
	test   func(context.Context) error
}

func (s *stubFeishuService) Query(ctx context.Context) (schema.FeishuSetting, error) {
	return s.query(ctx)
}
func (s *stubFeishuService) Update(ctx context.Context, args schema.FeishuUpdateArgs) error {
	return s.update(ctx, args)
}
func (s *stubFeishuService) Test(ctx context.Context) error { return s.test(ctx) }

func TestFeishuAPIHandlers(t *testing.T) {
	var updated bool
	stub := &stubFeishuService{
		query: func(context.Context) (schema.FeishuSetting, error) {
			return schema.FeishuSetting{Enabled: true, WebhookMasked: "https://example.com/hook"}, nil
		},
		update: func(_ context.Context, args schema.FeishuUpdateArgs) error {
			updated = args.Enabled
			return nil
		},
		test: func(context.Context) error { return nil },
	}
	app := fiber.New()
	api := NewFeishuAPI(stub)
	app.Get("/query", api.Query)
	app.Post("/update", api.Update)
	app.Post("/test", api.Test)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/query", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK || !strings.Contains(string(body), "webhook_masked") {
		t.Fatalf("query = %d %s", resp.StatusCode, body)
	}

	req := httptest.NewRequest(fiber.MethodPost, "/update", strings.NewReader(`{"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusNoContent || !updated {
		t.Fatalf("update = %d updated=%v", resp.StatusCode, updated)
	}

	stub.query = func(context.Context) (schema.FeishuSetting, error) {
		return schema.FeishuSetting{}, errors.New("db down")
	}
	resp, err = app.Test(httptest.NewRequest(fiber.MethodGet, "/query", nil))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("query error = %d, want 500", resp.StatusCode)
	}
}
