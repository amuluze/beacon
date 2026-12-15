package agent

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"beacon/pkg/edition"
	"beacon/service/model"
	"common/database"
	tunnelpkg "common/rpc/tunnel"

	"github.com/gofiber/fiber/v2"
)

func newAgentTestDB(t *testing.T) *database.DB {
	t.Helper()

	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "agent")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.Agent), new(model.EditionBinding)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

// TestAdmitCommunityBindsFirstAgent 验证 Community 准入只绑定首个 Agent；
// 重复注册同一 Agent 幂等，第二个新 Agent 被拒绝。
func TestAdmitCommunityBindsFirstAgent(t *testing.T) {
	if edition.NewPolicy().Edition() != edition.Community {
		t.Skip("community admission is only enforced by the default build")
	}
	db := newAgentTestDB(t)
	service := NewAgentService(NewAgentRepo(db))

	if err := service.AdmitReport("agent-a"); !errors.Is(err, ErrCommunityAgentBound) {
		t.Fatalf("report before tunnel admit error = %v, want ErrCommunityAgentBound", err)
	}
	if err := service.Admit("agent-a"); err != nil {
		t.Fatalf("first admit: %v", err)
	}
	if err := service.Admit("agent-a"); err != nil {
		t.Fatalf("repeat admit: %v", err)
	}
	if err := service.AdmitReport("agent-a"); err != nil {
		t.Fatalf("bound report admit: %v", err)
	}
	if err := service.AdmitReport("agent-b"); !errors.Is(err, ErrCommunityAgentBound) {
		t.Fatalf("other report admit error = %v, want ErrCommunityAgentBound", err)
	}
	if err := service.Admit("agent-b"); !errors.Is(err, ErrCommunityAgentBound) {
		t.Fatalf("second agent error = %v, want ErrCommunityAgentBound", err)
	}
}

// TestAdmitCommunityBindsExistingAgentBeforeNewAdmission 覆盖存量升级：
// 已存在多个 Agent 时，首个重连的已知 Agent 获得绑定，其他已知 Agent 被拒绝。
func TestAdmitCommunityBindsExistingAgentBeforeNewAdmission(t *testing.T) {
	if edition.NewPolicy().Edition() != edition.Community {
		t.Skip("community admission is only enforced by the default build")
	}
	db := newAgentTestDB(t)
	createAgent(t, db, model.Agent{AgentID: "legacy-a"})
	createAgent(t, db, model.Agent{AgentID: "legacy-b"})
	service := NewAgentService(NewAgentRepo(db))

	if err := service.Admit("legacy-a"); err != nil {
		t.Fatalf("first known admit: %v", err)
	}
	if err := service.Admit("legacy-b"); !errors.Is(err, ErrCommunityAgentBound) {
		t.Fatalf("second known agent error = %v, want ErrCommunityAgentBound", err)
	}
	if err := service.Admit("legacy-a"); err != nil {
		t.Fatalf("bound agent reconnect: %v", err)
	}
}

func createAgent(t *testing.T, db *database.DB, agent model.Agent) {
	t.Helper()
	if err := db.Create(&agent).Error; err != nil {
		t.Fatalf("create agent %q: %v", agent.AgentID, err)
	}
}

func TestServiceListDoesNotExposePersistedOnlineWithoutLiveTunnel(t *testing.T) {
	db := newAgentTestDB(t)
	createAgent(t, db, model.Agent{
		AgentID:  "stale-agent",
		LastSeen: time.Now().Add(-time.Hour),
		Status:   "online",
	})

	service := NewAgentService(NewAgentRepo(db))
	service.SetTunnel(tunnelpkg.NewServerTunnel())
	if err := db.Model(&model.Agent{}).
		Where("agent_id = ?", "stale-agent").
		Update("status", "online").Error; err != nil {
		t.Fatalf("restore stale status fixture: %v", err)
	}

	agents, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list agents: %v", err)
	}
	if len(agents) != 1 {
		t.Fatalf("agent count = %d, want 1", len(agents))
	}
	if got := agents[0].Status; got != "offline" {
		t.Fatalf("status = %q, want offline without a live tunnel", got)
	}
	var stored model.Agent
	if err := db.Where("agent_id = ?", "stale-agent").First(&stored).Error; err != nil {
		t.Fatalf("query stored agent: %v", err)
	}
	if got := stored.Status; got != "online" {
		t.Fatalf("stored status = %q, want online to prove list projection is read-only", got)
	}
}

type stubOnlineChecker map[string]bool

func (s stubOnlineChecker) IsOnline(agentID string) bool {
	return s[agentID]
}

func TestServiceListProjectsLiveTunnelAsOnline(t *testing.T) {
	db := newAgentTestDB(t)
	createAgent(t, db, model.Agent{
		AgentID:  "live-agent",
		LastSeen: time.Now(),
		Status:   "offline",
	})

	service := NewAgentService(NewAgentRepo(db))
	service.tunnel = stubOnlineChecker{"live-agent": true}

	agents, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list agents: %v", err)
	}
	if len(agents) != 1 {
		t.Fatalf("agent count = %d, want 1", len(agents))
	}
	if got := agents[0].Status; got != "online" {
		t.Fatalf("status = %q, want online for a live tunnel", got)
	}
}

func TestSetTunnelResetsPersistedConnectionStatus(t *testing.T) {
	db := newAgentTestDB(t)
	lastSeen := time.Now().Add(-time.Hour)
	createAgent(t, db, model.Agent{
		AgentID:  "stale-agent",
		LastSeen: lastSeen,
		Status:   "online",
	})

	service := NewAgentService(NewAgentRepo(db))
	service.SetTunnel(tunnelpkg.NewServerTunnel())

	var stored model.Agent
	if err := db.Where("agent_id = ?", "stale-agent").First(&stored).Error; err != nil {
		t.Fatalf("query stored agent: %v", err)
	}
	if got := stored.Status; got != "offline" {
		t.Fatalf("stored status = %q, want offline after tunnel initialization", got)
	}
	if !stored.LastSeen.Equal(lastSeen) {
		t.Fatalf("last_seen = %v, want unchanged %v", stored.LastSeen, lastSeen)
	}
}

func TestSetNilTunnelProjectsAgentsOffline(t *testing.T) {
	db := newAgentTestDB(t)
	createAgent(t, db, model.Agent{
		AgentID:  "stale-agent",
		LastSeen: time.Now().Add(-time.Hour),
		Status:   "online",
	})

	service := NewAgentService(NewAgentRepo(db))
	service.SetTunnel(nil)

	agents, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list agents: %v", err)
	}
	if len(agents) != 1 || agents[0].Status != "offline" {
		t.Fatalf("agents = %#v, want one offline agent", agents)
	}
}

func TestUpgradeAPIValidatesAgentID(t *testing.T) {
	app := fiber.New()
	api := NewAgentAPI(NewAgentService(nil))
	app.Post("/upgrade", api.Upgrade)

	request := httptest.NewRequest(http.MethodPost, "/upgrade", bytes.NewBufferString(`{"agent_id":"bad/id"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
}

func TestUpdateSettingAPIRejectsMissingFieldAndPersistsToggle(t *testing.T) {
	db := newUpdaterTestDB(t)
	repo := NewAgentRepo(db)
	service := NewAgentService(repo)
	api := NewAgentAPI(service)
	app := fiber.New()
	app.Get("/update_setting", api.UpdateSetting)
	app.Post("/update_setting", api.SetUpdateSetting)

	send := func(body string) int {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/update_setting", bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		return response.StatusCode
	}

	if got := send(`{}`); got != http.StatusBadRequest {
		t.Fatalf("missing auto_update status = %d, want 400", got)
	}
	if got := send(`{"auto_update":false}`); got != http.StatusOK {
		t.Fatalf("disable status = %d, want 200", got)
	}
	if enabled, err := repo.AutoUpdateEnabled(context.Background()); err != nil || enabled {
		t.Fatalf("after disable = (%v, %v), want (false, nil)", enabled, err)
	}
	if got := send(`{"auto_update":true}`); got != http.StatusOK {
		t.Fatalf("enable status = %d, want 200", got)
	}
	if enabled, err := repo.AutoUpdateEnabled(context.Background()); err != nil || !enabled {
		t.Fatalf("after enable = (%v, %v), want (true, nil)", enabled, err)
	}

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/update_setting", nil))
	if err != nil {
		t.Fatalf("app.Test GET: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get setting status = %d, want 200", response.StatusCode)
	}
}

func TestUpgradeAPITriggersConfiguredUpdater(t *testing.T) {
	db := newUpdaterTestDB(t)
	createAgent(t, db, model.Agent{
		AgentID: "agent-api",
		Version: "v3.0.5",
		OS:      "linux",
		Arch:    "amd64",
	})
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "api-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	service := NewAgentService(NewAgentRepo(db))
	service.SetUpdater(updater)
	app := fiber.New()
	app.Post("/upgrade", NewAgentAPI(service).Upgrade)

	request := httptest.NewRequest(http.MethodPost, "/upgrade", bytes.NewBufferString(`{"agent_id":"agent-api"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if calls := caller.snapshot(); len(calls) != 1 || calls[0].agentID != "agent-api" {
		t.Fatalf("calls = %#v", calls)
	}
}

func TestOnAgentConnectPersistsRegistrationMetadataOnExistingRow(t *testing.T) {
	db := newAgentTestDB(t)
	createAgent(t, db, model.Agent{
		AgentID: "node-01",
		Status:  "offline",
	})

	service := NewAgentService(NewAgentRepo(db))
	service.OnAgentConnect(tunnelpkg.AgentInfo{
		AgentID: "node-01",
		Version: "v3.0.12",
		OS:      "linux",
		Arch:    "amd64",
	})

	var stored model.Agent
	if err := db.Where("agent_id = ?", "node-01").First(&stored).Error; err != nil {
		t.Fatalf("load agent: %v", err)
	}
	if stored.Version != "v3.0.12" || stored.OS != "linux" || stored.Arch != "amd64" {
		t.Fatalf("metadata = version %q os %q arch %q, want v3.0.12/linux/amd64", stored.Version, stored.OS, stored.Arch)
	}
	if stored.Status != "online" {
		t.Fatalf("status = %q, want online", stored.Status)
	}

	// Second registration with a newer version must keep the row updated.
	service.OnAgentConnect(tunnelpkg.AgentInfo{
		AgentID: "node-01",
		Version: "v3.0.13",
		OS:      "linux",
		Arch:    "amd64",
	})
	if err := db.Where("agent_id = ?", "node-01").First(&stored).Error; err != nil {
		t.Fatalf("reload agent: %v", err)
	}
	if stored.Version != "v3.0.13" {
		t.Fatalf("version = %q, want v3.0.13", stored.Version)
	}
}
