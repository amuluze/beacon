package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"beacon/service/schema"

	"github.com/gofiber/fiber/v2"
)

func TestSystemAPIVersion(t *testing.T) {
	app := fiber.New()
	api := NewSystemAPI(func() schema.SystemVersion {
		return schema.SystemVersion{
			Version:         "v3.1.9-beta.2",
			UpdateAvailable: true,
			LatestVersion:   "v3.1.9",
			ReleaseNotes:    "notes",
			CheckedAt:       "2026-11-25T00:00:00Z",
		}
	})
	app.Get("/version", api.Version)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/version", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var payload schema.SystemVersion
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Version != "v3.1.9-beta.2" || !payload.UpdateAvailable ||
		payload.LatestVersion != "v3.1.9" || payload.ReleaseNotes != "notes" ||
		payload.CheckedAt == "" {
		t.Fatalf("payload = %+v", payload)
	}
}
