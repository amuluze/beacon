package api

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"beacon/service/mail/service"
	"beacon/service/model"
	"beacon/service/schema"
	"beacon/service/testutil"

	"github.com/gofiber/fiber/v2"
)

func newMailAPIApp(t *testing.T, repo *testutil.FakeMailRepo, alarm *testutil.FakeAlarmRepo) *fiber.App {
	t.Helper()
	app := fiber.New()
	api := NewMailAPI(service.NewMailService(repo, alarm))
	app.Get("/mail_query", api.MailQuery)
	app.Post("/mail_create", api.MailCreate)
	app.Post("/mail_update", api.MailUpdate)
	app.Post("/mail_test", api.MailTest)
	return app
}

func TestMailAPIQueryAndCreate(t *testing.T) {
	repo := testutil.NewFakeMailRepo()
	repo.MailQueryFn = func(context.Context) (model.Mail, error) {
		return model.Mail{Server: "smtp.example.com", Port: 587, Sender: "from@example.com", Receiver: "to@example.com"}, nil
	}
	var created bool
	repo.MailCreateFn = func(_ context.Context, args schema.MailCreateArgs) error {
		created = args.Server == "smtp.example.com" && args.Port == 587
		return nil
	}
	app := newMailAPIApp(t, repo, testutil.NewFakeAlarmRepo())

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/mail_query", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK || !strings.Contains(string(body), "smtp.example.com") ||
		strings.Contains(string(body), "password") {
		t.Fatalf("mail_query = %d %s", resp.StatusCode, body)
	}

	req := httptest.NewRequest(fiber.MethodPost, "/mail_create", strings.NewReader(`{"server":"smtp.example.com","port":587,"sender":"from@example.com","password":"secret","receiver":"to@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusNoContent || !created {
		t.Fatalf("mail_create = %d, created=%v", resp.StatusCode, created)
	}

	resp, err = app.Test(httptest.NewRequest(fiber.MethodPost, "/mail_create", strings.NewReader(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("invalid mail_create = %d, want 400", resp.StatusCode)
	}
}

func TestMailAPIUpdateTestAndErrors(t *testing.T) {
	repo := testutil.NewFakeMailRepo()
	alarm := testutil.NewFakeAlarmRepo()
	alarm.AlarmMessageSettingQueryFn = func(context.Context) (model.AlarmMessageSetting, error) {
		return model.AlarmMessageSetting{MessageTitle: "Beacon Alert"}, nil
	}
	var testedTitle string
	repo.MailTestFn = func(_ context.Context, _ schema.MailTestArgs, title string) error {
		testedTitle = title
		return nil
	}
	app := newMailAPIApp(t, repo, alarm)

	req := httptest.NewRequest(fiber.MethodPost, "/mail_test", strings.NewReader(`{"receiver":"to@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusNoContent || testedTitle != "Beacon Alert" {
		t.Fatalf("mail_test = %d title=%q", resp.StatusCode, testedTitle)
	}

	repo.MailUpdateFn = func(context.Context, schema.MailUpdateArgs) error { return errors.New("db down") }
	req = httptest.NewRequest(fiber.MethodPost, "/mail_update", strings.NewReader(`{"id":1,"server":"smtp.example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("mail_update error = %d, want 500", resp.StatusCode)
	}
}
