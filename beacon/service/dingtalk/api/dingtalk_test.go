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

type stubDingTalkService struct {
	query  func(context.Context) (schema.DingTalkSetting, error)
	update func(context.Context, schema.DingTalkUpdateArgs) error
	test   func(context.Context) error
}

func (s *stubDingTalkService) Query(ctx context.Context) (schema.DingTalkSetting, error) {
	return s.query(ctx)
}
func (s *stubDingTalkService) Update(ctx context.Context, args schema.DingTalkUpdateArgs) error {
	return s.update(ctx, args)
}
func (s *stubDingTalkService) Test(ctx context.Context) error { return s.test(ctx) }

func TestDingTalkAPIHandlers(t *testing.T) {
	var updated bool
	stub := &stubDingTalkService{
		query: func(context.Context) (schema.DingTalkSetting, error) {
			return schema.DingTalkSetting{Enabled: true, WebhookMasked: "https://example.com/hook"}, nil
		},
		update: func(_ context.Context, args schema.DingTalkUpdateArgs) error {
			updated = args.Enabled
			return nil
		},
		test: func(context.Context) error { return nil },
	}
	app := fiber.New()
	api := NewDingTalkAPI(stub)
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

	req = httptest.NewRequest(fiber.MethodPost, "/update", strings.NewReader(`{"webhook":"`+strings.Repeat("x", 2049)+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("invalid update = %d, want 400", resp.StatusCode)
	}

	stub.test = func(context.Context) error { return errors.New("send failed") }
	req = httptest.NewRequest(fiber.MethodPost, "/test", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("test error = %d, want 500", resp.StatusCode)
	}
}
