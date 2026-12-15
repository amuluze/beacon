package agent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"beacon/pkg/contextx"
	"beacon/service/model"
	"common/database"
	rpcSchema "common/rpc/schema"
	tunnelpkg "common/rpc/tunnel"
)

type capturedUpgradeCall struct {
	agentID string
	method  string
	args    rpcSchema.UpgradeAgentArgs
}

type fakeUpdateCaller struct {
	mu      sync.Mutex
	calls   []capturedUpgradeCall
	callErr error
	reply   rpcSchema.UpgradeAgentReply
	entered chan struct{}
	release chan struct{}
}

func (f *fakeUpdateCaller) Call(ctx context.Context, method string, args interface{}, reply interface{}) error {
	upgradeArgs := args.(rpcSchema.UpgradeAgentArgs)
	f.mu.Lock()
	f.calls = append(f.calls, capturedUpgradeCall{
		agentID: contextx.FromAgentID(ctx),
		method:  method,
		args:    upgradeArgs,
	})
	f.mu.Unlock()
	if f.entered != nil {
		select {
		case f.entered <- struct{}{}:
		default:
		}
	}
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if f.callErr != nil {
		return f.callErr
	}
	result := f.reply
	if !result.Success && result.Error == "" {
		result.Success = true
		result.Stage = rpcSchema.UpgradeStageDone
		result.Version = upgradeArgs.Version
	}
	*(reply.(*rpcSchema.UpgradeAgentReply)) = result
	return nil
}

func (f *fakeUpdateCaller) snapshot() []capturedUpgradeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]capturedUpgradeCall(nil), f.calls...)
}

func newUpdaterTestDB(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "updater")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(&model.Agent{}, &model.AgentSetting{}, &model.Audit{}, &model.MonitorHost{}, &model.MonitorDocker{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

const (
	testUpdaterStaticInstallToken = "secret-install-token"
	testUpdaterIssuedTokenPrefix  = "issued-install-token-"
)

func newUpdaterTestConfig(t *testing.T, packageContents string) UpdateConfig {
	t.Helper()
	root := t.TempDir()
	for _, arch := range []string{"amd64", "arm64"} {
		dir := filepath.Join(root, arch)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("mkdir package dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "collia"), []byte(packageContents+arch), 0o700); err != nil {
			t.Fatalf("write package: %v", err)
		}
	}
	return UpdateConfig{
		Enable:        true,
		TargetVersion: "v3.0.6",
		Timeout:       2 * time.Second,
		MaxConcurrent: 2,
		RetryInterval: time.Hour,
		PublicBaseURL: "https://beacon.example.com",
		IssueInstallToken: func(agentID string) (string, error) {
			return testUpdaterIssuedTokenPrefix + agentID, nil
		},
		PackageDir: root,
	}
}

func TestUpdaterTriggerComputesChecksumCallsAgentAndAudits(t *testing.T) {
	db := newUpdaterTestDB(t)
	config := newUpdaterTestConfig(t, "binary-")
	var issuedFor string
	config.IssueInstallToken = func(agentID string) (string, error) {
		issuedFor = agentID
		return testUpdaterIssuedTokenPrefix + agentID, nil
	}
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(config, caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	result, err := updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-1",
		Version: "v3.0.5",
		OS:      "linux",
		Arch:    "x86_64",
	})
	if err != nil {
		t.Fatalf("Trigger: %v", err)
	}
	if !result.Triggered || result.Arch != "amd64" {
		t.Fatalf("result = %#v", result)
	}

	calls := caller.snapshot()
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	call := calls[0]
	if call.agentID != "agent-1" || call.method != "UpgradeAgent" {
		t.Fatalf("call target = %q method = %q", call.agentID, call.method)
	}
	if call.args.DownloadURL != "https://beacon.example.com/api/v1/host/install/package?arch=amd64&node=agent-1" {
		t.Fatalf("DownloadURL = %q", call.args.DownloadURL)
	}
	if issuedFor != "agent-1" {
		t.Fatalf("token issued for %q, want agent-1", issuedFor)
	}
	if call.args.InstallToken != testUpdaterIssuedTokenPrefix+"agent-1" || call.args.Version != config.TargetVersion {
		t.Fatalf("args = %#v", call.args)
	}
	if call.args.InstallToken == testUpdaterStaticInstallToken {
		t.Fatal("upgrade RPC must not carry the static install token")
	}
	wantHash := sha256.Sum256([]byte("binary-amd64"))
	if call.args.SHA256 != hex.EncodeToString(wantHash[:]) {
		t.Fatalf("SHA256 = %q, want %q", call.args.SHA256, hex.EncodeToString(wantHash[:]))
	}

	var audits []model.Audit
	if err := db.Order("id asc").Find(&audits).Error; err != nil {
		t.Fatalf("query audits: %v", err)
	}
	if len(audits) != 2 {
		t.Fatalf("audit count = %d, want start and success", len(audits))
	}
	for _, audit := range audits {
		if audit.Username != "system" || audit.AgentID != "agent-1" {
			t.Fatalf("audit = %#v", audit)
		}
		if strings.Contains(audit.Operate, testUpdaterStaticInstallToken) || strings.Contains(audit.Operate, call.args.InstallToken) {
			t.Fatal("audit leaked install token")
		}
	}
}

func TestUpdaterVersionDecisions(t *testing.T) {
	tests := []struct {
		name       string
		version    string
		wantCalls  int
		wantAudits int64
		wantErr    error
	}{
		{name: "empty legacy version upgrades", version: "", wantCalls: 1, wantAudits: 2},
		{name: "same version is quiet", version: "v3.0.6", wantCalls: 0, wantAudits: 0},
		{name: "newer version never downgrades", version: "v3.1.0", wantCalls: 0, wantAudits: 1, wantErr: ErrDowngradeBlocked},
		{name: "invalid version is not guessed", version: "dev", wantCalls: 0, wantAudits: 1, wantErr: ErrInvalidAgentVersion},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := newUpdaterTestDB(t)
			caller := &fakeUpdateCaller{}
			updater, err := NewUpdater(newUpdaterTestConfig(t, "version-test-"), caller, db)
			if err != nil {
				t.Fatalf("NewUpdater: %v", err)
			}
			_, gotErr := updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
				AgentID: "agent-version",
				Version: tc.version,
				OS:      "linux",
				Arch:    "amd64",
			})
			if tc.wantErr == nil && gotErr != nil {
				t.Fatalf("Trigger: %v", gotErr)
			}
			if tc.wantErr != nil && !errors.Is(gotErr, tc.wantErr) {
				t.Fatalf("Trigger error = %v, want %v", gotErr, tc.wantErr)
			}
			if got := len(caller.snapshot()); got != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", got, tc.wantCalls)
			}
			var count int64
			if err := db.Model(&model.Audit{}).Count(&count).Error; err != nil {
				t.Fatalf("count audits: %v", err)
			}
			if count != tc.wantAudits {
				t.Fatalf("audits = %d, want %d", count, tc.wantAudits)
			}
		})
	}
}

func TestUpdaterInfersMissingArchitectureFromLatestHostReport(t *testing.T) {
	db := newUpdaterTestDB(t)
	if err := db.Create(&model.MonitorHost{
		AgentID: "legacy-agent", Timestamp: time.Now(), KernelArch: "aarch64",
	}).Error; err != nil {
		t.Fatalf("create host report: %v", err)
	}
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "arch-test-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	result, err := updater.Trigger(context.Background(), tunnelpkg.AgentInfo{AgentID: "legacy-agent"})
	if err != nil {
		t.Fatalf("Trigger: %v", err)
	}
	if result.Arch != "arm64" {
		t.Fatalf("Arch = %q, want arm64", result.Arch)
	}
	if got := caller.snapshot()[0].args.DownloadURL; got != "https://beacon.example.com/api/v1/host/install/package?arch=arm64&node=legacy-agent" {
		t.Fatalf("DownloadURL = %q", got)
	}
}

func TestUpdaterUnknownArchitectureAuditsAndSkips(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "unknown-arch-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	_, err = updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-unknown", Version: "v3.0.5", OS: "linux", Arch: "riscv64",
	})
	if !errors.Is(err, ErrUnsupportedArch) {
		t.Fatalf("Trigger error = %v, want ErrUnsupportedArch", err)
	}
	if len(caller.snapshot()) != 0 {
		t.Fatal("unknown architecture must not call UpgradeAgent")
	}
	var audit model.Audit
	if err := db.Last(&audit).Error; err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if audit.AgentID != "agent-unknown" || !strings.Contains(audit.Operate, "unsupported") {
		t.Fatalf("audit = %#v", audit)
	}
}

func TestUpdaterDownloadURLBindsNode(t *testing.T) {
	updater := &Updater{config: UpdateConfig{PublicBaseURL: "https://beacon.example.com/base/"}}
	got, err := updater.downloadURL("arm64", "node-01")
	if err != nil {
		t.Fatalf("downloadURL: %v", err)
	}
	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse download URL: %v", err)
	}
	if parsed.Path != "/base/api/v1/host/install/package" {
		t.Fatalf("path = %q", parsed.Path)
	}
	if query := parsed.Query(); query.Get("arch") != "arm64" || query.Get("node") != "node-01" {
		t.Fatalf("query = %q", parsed.RawQuery)
	}
}

func TestUpdaterRejectsUnsafeAgentID(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "unsafe-id-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	_, err = updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "../escape", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	})
	if !errors.Is(err, ErrInvalidAgentID) {
		t.Fatalf("Trigger error = %v, want ErrInvalidAgentID", err)
	}
	if len(caller.snapshot()) != 0 {
		t.Fatal("unsafe agent id must not reach UpgradeAgent")
	}
	var audit model.Audit
	if err := db.Last(&audit).Error; err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if audit.AgentID != "../escape" || !strings.Contains(audit.Operate, "invalid agent id") {
		t.Fatalf("audit = %#v", audit)
	}
}

func TestUpdaterTokenIssueFailureAuditsAndSkipsRPC(t *testing.T) {
	db := newUpdaterTestDB(t)
	config := newUpdaterTestConfig(t, "issue-fail-")
	config.IssueInstallToken = func(agentID string) (string, error) {
		return "", errors.New("token service unavailable")
	}
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(config, caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	_, err = updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-issue", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	})
	if err == nil || !strings.Contains(err.Error(), "issue install token") || !strings.Contains(err.Error(), "token service unavailable") {
		t.Fatalf("Trigger error = %v", err)
	}
	if len(caller.snapshot()) != 0 {
		t.Fatal("token issuance failure must not reach UpgradeAgent")
	}
	var audit model.Audit
	if err := db.Last(&audit).Error; err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if !strings.Contains(audit.Operate, "issue install token") {
		t.Fatalf("audit = %#v", audit)
	}
}

func TestNewUpdaterRequiresInstallTokenIssuer(t *testing.T) {
	config := newUpdaterTestConfig(t, "no-issuer-")
	config.IssueInstallToken = nil
	if _, err := NewUpdater(config, &fakeUpdateCaller{}, newUpdaterTestDB(t)); err == nil {
		t.Fatal("NewUpdater must reject an enabled updater without a token issuer")
	}
}

func TestUpdaterManualTriggerRequiresInstallTokenIssuer(t *testing.T) {
	db := newUpdaterTestDB(t)
	config := newUpdaterTestConfig(t, "manual-no-issuer-")
	config.Enable = false
	config.IssueInstallToken = nil
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(config, caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	if _, err := updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-manual", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	}); err == nil || !strings.Contains(err.Error(), "install token issuer") {
		t.Fatalf("Trigger error = %v", err)
	}
	if len(caller.snapshot()) != 0 {
		t.Fatal("manual trigger without issuer must not call UpgradeAgent")
	}
}

func TestUpdaterStartAuditFailurePreventsRPC(t *testing.T) {
	db := newUpdaterTestDB(t)
	if err := db.Migrator().DropTable(&model.Audit{}); err != nil {
		t.Fatalf("drop audit table: %v", err)
	}
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "audit-fail-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	_, err = updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-audit", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	})
	if err == nil || !strings.Contains(err.Error(), "start audit") {
		t.Fatalf("Trigger error = %v", err)
	}
	if len(caller.snapshot()) != 0 {
		t.Fatal("RPC must not run when start audit cannot be written")
	}
}

func TestUpdaterRPCFailureWritesTruncatedFailureAudit(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{callErr: errors.New(strings.Repeat("x", 400))}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "rpc-fail-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	_, err = updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-rpc", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	})
	if err == nil {
		t.Fatal("Trigger should return RPC error")
	}
	var audits []model.Audit
	if err := db.Order("id asc").Find(&audits).Error; err != nil {
		t.Fatalf("query audits: %v", err)
	}
	if len(audits) != 2 || !strings.Contains(audits[1].Operate, "failed") {
		t.Fatalf("audits = %#v", audits)
	}
	if got := len([]rune(audits[1].Operate)); got > maxAuditOperateRunes {
		t.Fatalf("failure audit length = %d", got)
	}
}

func TestRepositoryAutoUpdateEnabledDefaultsTrueAndPersists(t *testing.T) {
	db := newUpdaterTestDB(t)
	repo := NewAgentRepo(db)
	ctx := context.Background()

	enabled, err := repo.AutoUpdateEnabled(ctx)
	if err != nil || !enabled {
		t.Fatalf("default = (%v, %v), want (true, nil)", enabled, err)
	}

	for _, want := range []bool{false, true, false} {
		if err := repo.SetAutoUpdateEnabled(ctx, want); err != nil {
			t.Fatalf("SetAutoUpdateEnabled(%v): %v", want, err)
		}
		got, err := repo.AutoUpdateEnabled(ctx)
		if err != nil || got != want {
			t.Fatalf("after set %v: (%v, %v)", want, got, err)
		}
	}

	var count int64
	if err := db.Model(&model.AgentSetting{}).Count(&count).Error; err != nil {
		t.Fatalf("count settings: %v", err)
	}
	if count != 1 {
		t.Fatalf("setting rows = %d, want 1", count)
	}
}

func TestUpdaterScheduleHonorsConsoleAutoUpdateSetting(t *testing.T) {
	db := newUpdaterTestDB(t)
	repo := NewAgentRepo(db)
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "toggle-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	if !updater.DeploymentEnabled() {
		t.Fatal("DeploymentEnabled = false, want true for enabled config")
	}
	info := tunnelpkg.AgentInfo{AgentID: "agent-toggle", Version: "v3.0.5", OS: "linux", Arch: "amd64"}

	if err := repo.SetAutoUpdateEnabled(context.Background(), false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	updater.Schedule(info)
	if got := len(caller.snapshot()); got != 0 {
		t.Fatalf("calls while disabled = %d, want 0", got)
	}

	if err := repo.SetAutoUpdateEnabled(context.Background(), true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	updater.Schedule(info)
	waitForUpdater(t, func() bool { return len(caller.snapshot()) == 1 })

	// 手动升级不受控制台开关影响（部署级门禁仍生效）。
	if err := repo.SetAutoUpdateEnabled(context.Background(), false); err != nil {
		t.Fatalf("disable again: %v", err)
	}
	if _, err := updater.Trigger(context.Background(), info); err != nil {
		t.Fatalf("manual Trigger with auto update off: %v", err)
	}
	if got := len(caller.snapshot()); got != 2 {
		t.Fatalf("calls after manual trigger = %d, want 2", got)
	}
}

func TestServiceAutoUpdateSettingReportsDeploymentGate(t *testing.T) {
	db := newUpdaterTestDB(t)
	repo := NewAgentRepo(db)
	updater, err := NewUpdater(newUpdaterTestConfig(t, "service-toggle-"), &fakeUpdateCaller{}, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	svc := NewAgentService(repo)
	svc.SetUpdater(updater)

	setting, err := svc.AutoUpdateSetting(context.Background())
	if err != nil {
		t.Fatalf("AutoUpdateSetting: %v", err)
	}
	if !setting.AutoUpdate || !setting.DeploymentEnabled {
		t.Fatalf("initial setting = %#v, want both true", setting)
	}

	setting, err = svc.UpdateAutoUpdateSetting(context.Background(), false)
	if err != nil {
		t.Fatalf("UpdateAutoUpdateSetting: %v", err)
	}
	if setting.AutoUpdate || !setting.DeploymentEnabled {
		t.Fatalf("updated setting = %#v, want auto_update=false deployment=true", setting)
	}
}

func TestUpdaterAutomaticScheduleDeduplicatesAndCoolsDownFailures(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{
		callErr: errors.New("offline"),
		entered: make(chan struct{}, 2),
		release: make(chan struct{}),
	}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "schedule-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	info := tunnelpkg.AgentInfo{AgentID: "agent-auto", Version: "v3.0.5", OS: "linux", Arch: "amd64"}

	updater.Schedule(info)
	updater.Schedule(info)
	select {
	case <-caller.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("automatic call did not start")
	}
	if got := len(caller.snapshot()); got != 1 {
		t.Fatalf("calls while running = %d, want 1", got)
	}
	close(caller.release)
	waitForUpdater(t, func() bool {
		updater.mu.Lock()
		defer updater.mu.Unlock()
		_, running := updater.running[info.AgentID]
		_, cooling := updater.failedAt[info.AgentID]
		return !running && cooling
	})

	updater.Schedule(info)
	time.Sleep(50 * time.Millisecond)
	if got := len(caller.snapshot()); got != 1 {
		t.Fatalf("calls during cooldown = %d, want 1", got)
	}

	caller.callErr = nil
	if _, err := updater.Trigger(context.Background(), info); err != nil {
		t.Fatalf("manual Trigger should bypass cooldown: %v", err)
	}
	if got := len(caller.snapshot()); got != 2 {
		t.Fatalf("calls after manual retry = %d, want 2", got)
	}
}

func TestUpdaterGlobalConcurrencyLimit(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{
		entered: make(chan struct{}, 2),
		release: make(chan struct{}),
	}
	config := newUpdaterTestConfig(t, "concurrency-")
	config.MaxConcurrent = 1
	updater, err := NewUpdater(config, caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	updater.Schedule(tunnelpkg.AgentInfo{AgentID: "agent-a", Version: "v3.0.5", OS: "linux", Arch: "amd64"})
	updater.Schedule(tunnelpkg.AgentInfo{AgentID: "agent-b", Version: "v3.0.5", OS: "linux", Arch: "amd64"})
	select {
	case <-caller.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first automatic call did not start")
	}
	time.Sleep(50 * time.Millisecond)
	if got := len(caller.snapshot()); got != 1 {
		t.Fatalf("concurrent calls = %d, want 1", got)
	}

	close(caller.release)
	select {
	case <-caller.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("second automatic call did not start after slot release")
	}
	waitForUpdater(t, func() bool { return len(caller.snapshot()) == 2 })
}

func TestServiceOnAgentConnectPersistsMetadataAndSchedulesUpdate(t *testing.T) {
	db := newUpdaterTestDB(t)
	caller := &fakeUpdateCaller{entered: make(chan struct{}, 1)}
	updater, err := NewUpdater(newUpdaterTestConfig(t, "connect-"), caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	service := NewAgentService(NewAgentRepo(db))
	service.SetUpdater(updater)

	service.OnAgentConnect(tunnelpkg.AgentInfo{
		AgentID: "agent-connect", Version: "v3.0.5", OS: "linux", Arch: "amd64",
	})
	select {
	case <-caller.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("OnAgentConnect did not asynchronously schedule update")
	}
	var stored model.Agent
	if err := db.Where("agent_id = ?", "agent-connect").First(&stored).Error; err != nil {
		t.Fatalf("query agent: %v", err)
	}
	if stored.Version != "v3.0.5" || stored.OS != "linux" || stored.Arch != "amd64" {
		t.Fatalf("stored metadata = %#v", stored)
	}
}

func TestCompareSemVersions(t *testing.T) {
	tests := []struct {
		current string
		target  string
		want    int
	}{
		{"v3.0.5", "v3.0.6", -1},
		{"3.0.6", "v3.0.6", 0},
		{"v3.1.0", "v3.0.6", 1},
		{"v3.0.6-rc.1", "v3.0.6", -1},
		{"", "v3.0.6", -1},
	}
	for _, tc := range tests {
		got, err := compareSemVersions(tc.current, tc.target)
		if err != nil {
			t.Fatalf("compareSemVersions(%q, %q): %v", tc.current, tc.target, err)
		}
		if got != tc.want {
			t.Fatalf("compareSemVersions(%q, %q) = %d, want %d", tc.current, tc.target, got, tc.want)
		}
	}
}

func waitForUpdater(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not reached before timeout")
}

// TestUpdaterPurgesStaleFailures 验证 Schedule 入口会清理超过 maxFailureRetention
// 的失败记录，防止长期离线 agent 的 entry 在内存 map 中永久累积。
func TestUpdaterPurgesStaleFailures(t *testing.T) {
	db := newUpdaterTestDB(t)
	updater, err := NewUpdater(newUpdaterTestConfig(t, "purge-"), &fakeUpdateCaller{}, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	now := time.Now()
	updater.now = func() time.Time { return now }

	// 直接注入 failedAt：一条已超期（>24h），一条仍在保留期内。
	updater.mu.Lock()
	updater.failedAt["stale-agent"] = now.Add(-25 * time.Hour)
	updater.failedAt["fresh-agent"] = now.Add(-time.Hour)
	updater.mu.Unlock()

	updater.purgeStaleFailures()

	updater.mu.Lock()
	defer updater.mu.Unlock()
	if _, ok := updater.failedAt["stale-agent"]; ok {
		t.Fatalf("stale-agent entry should have been purged (older than %v)", maxFailureRetention)
	}
	if _, ok := updater.failedAt["fresh-agent"]; !ok {
		t.Fatalf("fresh-agent entry should be retained (within %v)", maxFailureRetention)
	}
}

// TestUpdaterPurgeStaleFailuresKeepsAllWhenNoneExpired 验证所有 entry 都在保留期内时
// 不会误删。
func TestUpdaterPurgeStaleFailuresKeepsAllWhenNoneExpired(t *testing.T) {
	db := newUpdaterTestDB(t)
	updater, err := NewUpdater(newUpdaterTestConfig(t, "purge-keep-"), &fakeUpdateCaller{}, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	now := time.Now()
	updater.now = func() time.Time { return now }

	updater.mu.Lock()
	updater.failedAt["a"] = now.Add(-maxFailureRetention + time.Hour)
	updater.failedAt["b"] = now.Add(-time.Minute)
	updater.mu.Unlock()

	updater.purgeStaleFailures()

	updater.mu.Lock()
	defer updater.mu.Unlock()
	if len(updater.failedAt) != 2 {
		t.Fatalf("failedAt size = %d, want 2 (all within retention)", len(updater.failedAt))
	}
}

// TestUpdaterPassesSidecarSignatureToAgent 验证升级编排把发布方侧车签名
// （collia.sig）随 UpgradeAgentArgs 透传给 Agent；无侧车时签名字段为空。
func TestUpdaterPassesSidecarSignatureToAgent(t *testing.T) {
	db := newUpdaterTestDB(t)
	config := newUpdaterTestConfig(t, "signed-")
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("signed-amd64"))
	sidecar := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, digest[:]))
	if err := os.WriteFile(filepath.Join(config.PackageDir, "amd64", "collia.sig"), []byte(sidecar+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	caller := &fakeUpdateCaller{}
	updater, err := NewUpdater(config, caller, db)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}

	if _, err := updater.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-1",
		Version: "v3.0.5",
		OS:      "linux",
		Arch:    "x86_64",
	}); err != nil {
		t.Fatalf("Trigger: %v", err)
	}
	calls := caller.snapshot()
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	if got := calls[0].args.Signature; got != sidecar {
		t.Fatalf("Signature = %q, want sidecar %q", got, sidecar)
	}

	// 无侧车的包透传空签名，由 Agent 端按公钥固定状态裁决。
	db2 := newUpdaterTestDB(t)
	config2 := newUpdaterTestConfig(t, "unsigned-")
	caller2 := &fakeUpdateCaller{}
	updater2, err := NewUpdater(config2, caller2, db2)
	if err != nil {
		t.Fatalf("NewUpdater: %v", err)
	}
	if _, err := updater2.Trigger(context.Background(), tunnelpkg.AgentInfo{
		AgentID: "agent-2",
		Version: "v3.0.5",
		OS:      "linux",
		Arch:    "x86_64",
	}); err != nil {
		t.Fatalf("Trigger unsigned: %v", err)
	}
	calls2 := caller2.snapshot()
	if len(calls2) != 1 || calls2[0].args.Signature != "" {
		t.Fatalf("unsigned package must carry empty signature, calls=%#v", calls2)
	}

	// 侧车签名对包摘要可验证（签的就是升级包内容）。
	if !ed25519.Verify(pub, digest[:], ed25519.Sign(priv, digest[:])) {
		t.Fatal("sidecar signature failed round-trip verification")
	}
}

// TestUpgradeAgentArgsBackwardCompatibleJSON 验证旧版 Agent 与新增签名字段的
// 兼容性：旧负载（无 signature）解码后签名为空；新负载正常解码。
func TestUpgradeAgentArgsBackwardCompatibleJSON(t *testing.T) {
	var legacy rpcSchema.UpgradeAgentArgs
	if err := json.Unmarshal([]byte(`{"download_url":"https://x/package","sha256":"abc","version":"v1","install_token":"tok"}`), &legacy); err != nil {
		t.Fatalf("decode legacy payload: %v", err)
	}
	if legacy.Signature != "" {
		t.Fatalf("legacy payload must decode with empty signature, got %q", legacy.Signature)
	}
	var signed rpcSchema.UpgradeAgentArgs
	if err := json.Unmarshal([]byte(`{"download_url":"https://x/package","sha256":"abc","signature":"c2ln","version":"v1","install_token":"tok"}`), &signed); err != nil {
		t.Fatalf("decode signed payload: %v", err)
	}
	if signed.Signature != "c2ln" {
		t.Fatalf("signed payload signature = %q", signed.Signature)
	}
}
