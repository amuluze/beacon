package report

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"beacon/pkg/contextx"
	"beacon/service/model"
	"common/database"
	rpcSchema "common/rpc/schema"

	"github.com/gofiber/fiber/v2"
)

const testReportToken = "secret-token"

// newTestApp 构造一个只挂载 HandleReport 的最小 Fiber app。
func newTestApp(t *testing.T, token string) (*fiber.App, func()) {
	t.Helper()
	return newTestAppWithValidator(t, token, nil)
}

func newTestAppWithValidator(t *testing.T, token string, validator func(agentID, token string) bool) (*fiber.App, func()) {
	t.Helper()
	return newTestAppWithHooks(t, token, validator, nil)
}

func newTestAppWithAdmission(t *testing.T, token string, admission func(agentID string) error) (*fiber.App, func()) {
	t.Helper()
	return newTestAppWithHooks(t, token, nil, admission)
}

func newTestAppWithHooks(t *testing.T, token string, validator func(agentID, token string) bool, admission func(agentID string) error) (*fiber.App, func()) {
	t.Helper()
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	if err := db.AutoMigrate(
		new(model.MonitorHost), new(model.MonitorCPU), new(model.MonitorMemory),
		new(model.MonitorDisk), new(model.MonitorNet), new(model.MonitorDocker),
		new(model.MonitorContainer), new(model.MonitorImage), new(model.MonitorNetwork),
	); err != nil {
		db.Close()
		t.Fatalf("auto migrate: %v", err)
	}

	svc := NewService(db, token)
	svc.SetTokenValidator(validator)
	svc.SetAdmission(admission)
	app := fiber.New()
	app.Post("/api/v1/host/report", svc.HandleReport)
	return app, func() { db.Close() }
}

func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

func TestHandleReport_RejectsAdmissionDenied(t *testing.T) {
	app, cleanup := newTestAppWithAdmission(t, testReportToken, func(agentID string) error {
		return errors.New("community agent limit reached")
	})
	defer cleanup()

	now := time.Now()
	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-b",
		Host:    rpcSchema.HostReport{Timestamp: now, Hostname: "host-b"},
		CPU:     rpcSchema.CPUReport{Timestamp: now, CPUPercent: 1},
		Memory:  rpcSchema.MemoryReport{Timestamp: now, MemPercent: 1},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("admission denial status = %d, want 403", resp.StatusCode)
	}
}

func TestHandleReport_AcceptsAdmittedAgent(t *testing.T) {
	app, cleanup := newTestAppWithAdmission(t, testReportToken, func(agentID string) error {
		if agentID != "agent-a" {
			return errors.New("wrong agent")
		}
		return nil
	})
	defer cleanup()

	now := time.Now()
	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host:    rpcSchema.HostReport{Timestamp: now, Hostname: "host-a"},
		CPU:     rpcSchema.CPUReport{Timestamp: now, CPUPercent: 1},
		Memory:  rpcSchema.MemoryReport{Timestamp: now, MemPercent: 1},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("admitted report status = %d, want 200", resp.StatusCode)
	}
}

func TestHandleReport_RejectsMissingAgentID(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{
		Host: rpcSchema.HostReport{
			Timestamp: time.Now(),
			Hostname:  "test-host",
		},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", resp.StatusCode, string(respBody))
	}
	if !strings.Contains(string(respBody), contextx.ErrMissingAgentID.Error()) {
		t.Fatalf("expected ErrMissingAgentID in body, got: %s", string(respBody))
	}
}

func TestHandleReport_RejectsInvalidAgentID(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent/evil",
		Host: rpcSchema.HostReport{
			Timestamp: time.Now(),
		},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for invalid agent_id, got %d", resp.StatusCode)
	}
}

func TestHandleReport_AcceptsValidBatch(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	now := time.Now()
	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host: rpcSchema.HostReport{
			Timestamp: now, Hostname: "host-a",
		},
		CPU: rpcSchema.CPUReport{
			Timestamp: now, CPUPercent: 42.0,
		},
		Memory: rpcSchema.MemoryReport{
			Timestamp: now, MemPercent: 55.0, MemTotal: 8192, MemUsed: 4096,
		},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(respBody))
	}
	if !strings.Contains(string(respBody), `"ok":true`) {
		t.Fatalf("expected ok response, got: %s", string(respBody))
	}
}

func TestHandleReport_AcceptsPerAgentToken(t *testing.T) {
	app, cleanup := newTestAppWithValidator(t, testReportToken, func(agentID, token string) bool {
		return agentID == "agent-a" && token == "derived-a"
	})
	defer cleanup()

	now := time.Now()
	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host:    rpcSchema.HostReport{Timestamp: now, Hostname: "host-a"},
		CPU:     rpcSchema.CPUReport{Timestamp: now, CPUPercent: 42.0},
		Memory:  rpcSchema.MemoryReport{Timestamp: now, MemPercent: 55.0, MemTotal: 8192, MemUsed: 4096},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", "derived-a")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK {
		responseBody, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200 for per-agent token, got %d: %s", resp.StatusCode, string(responseBody))
	}

	// 节点令牌不能跨 Agent 复用。
	body = mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-b",
		Host:    rpcSchema.HostReport{Timestamp: now, Hostname: "host-b"},
		CPU:     rpcSchema.CPUReport{Timestamp: now, CPUPercent: 1},
		Memory:  rpcSchema.MemoryReport{Timestamp: now, MemPercent: 1},
	})
	req = httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", "derived-a")
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test cross-agent: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("cross-agent token status = %d, want 401", resp.StatusCode)
	}
}

func TestHandleReport_RejectsInvalidToken(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host: rpcSchema.HostReport{
			Timestamp: time.Now(),
		},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	// 不设置 token header

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", resp.StatusCode)
	}
}

func TestHandleReport_AcceptsWithValidToken(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	now := time.Now()
	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host: rpcSchema.HostReport{
			Timestamp: now, Hostname: "host-a",
		},
	})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", testReportToken)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestHandleReport_RejectsQueryTokenFallback(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{AgentID: "agent-a"})
	req := httptest.NewRequest("POST", "/api/v1/host/report?token=secret-token", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("query token status = %d, want 401", resp.StatusCode)
	}
}

func TestHandleReport_RejectsWhenServerTokenIsNotConfigured(t *testing.T) {
	app, cleanup := newTestApp(t, "")
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{AgentID: "agent-a"})
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("unconfigured token status = %d, want 503", resp.StatusCode)
	}
}

// TestHandleReport_RejectsEphemeralInstallToken 验证上报分域：短时安装令牌
// 只服务安装期端点，不得用于伪造 Agent 监控数据上报。
func TestHandleReport_RejectsEphemeralInstallToken(t *testing.T) {
	app, cleanup := newTestApp(t, testReportToken)
	defer cleanup()

	body := mustMarshal(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host: rpcSchema.HostReport{
			Timestamp: time.Now(),
			Hostname:  "host-a",
		},
	})
	// 结构合法的短时令牌：bpit.<远期过期>.<nonce>.<hmac 形态>。
	ephemeral := "bpit.4102444800." + strings.Repeat("A", 32) + "." + strings.Repeat("B", 43)
	req := httptest.NewRequest("POST", "/api/v1/host/report", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Install-Token", ephemeral)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("ephemeral token report = %d, want 401", resp.StatusCode)
	}
}
