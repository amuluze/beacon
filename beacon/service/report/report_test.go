package report

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"beacon/pkg/contextx"
	"beacon/service/model"
	"common/database"
	rpcSchema "common/rpc/schema"
)

func newTestDB(t *testing.T) *database.DB {
	t.Helper()

	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)

	if err := db.AutoMigrate(
		new(model.MonitorHost),
		new(model.MonitorCPU),
		new(model.MonitorMemory),
		new(model.MonitorDisk),
		new(model.MonitorNet),
		new(model.MonitorNetConn),
		new(model.MonitorDocker),
		new(model.MonitorContainer),
		new(model.MonitorImage),
		new(model.MonitorNetwork),
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

func TestStoreRejectsMissingAgentID(t *testing.T) {
	svc := NewService(newTestDB(t), "")

	if err := svc.Store(rpcSchema.MonitorReportArgs{}); !errors.Is(err, contextx.ErrMissingAgentID) {
		t.Fatalf("error = %v, want ErrMissingAgentID", err)
	}
}

// TestStoreRejectsInvalidAgentID 验证非法格式 agent_id 被拒绝。
// Domain R005 约束：缺失 Agent 标识的监控上报必须被拒绝。
func TestStoreRejectsInvalidAgentID(t *testing.T) {
	svc := NewService(newTestDB(t), "")

	// Invalid characters (spaces, slashes, etc.) should be rejected
	if err := svc.Store(rpcSchema.MonitorReportArgs{AgentID: "agent/evil"}); err == nil {
		t.Fatalf("expected error for invalid agent_id, got nil")
	}
	if err := svc.Store(rpcSchema.MonitorReportArgs{AgentID: "agent evil"}); err == nil {
		t.Fatalf("expected error for invalid agent_id with space, got nil")
	}
}

func TestStorePersistsReportBatch(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, "")
	now := time.Now()

	err := svc.Store(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		Host: rpcSchema.HostReport{
			Timestamp: now,
			Hostname:  "host-a",
		},
		CPU: rpcSchema.CPUReport{
			Timestamp:  now,
			CPUPercent: 12.5,
			CPUCount:   8,
		},
		Memory: rpcSchema.MemoryReport{
			Timestamp:  now,
			MemPercent: 33.3,
			MemTotal:   1024,
			MemUsed:    512,
		},
		Docker: rpcSchema.DockerReport{
			Timestamp:     now,
			DockerVersion: "27.0",
		},
		Disks: []rpcSchema.DiskReport{{
			Timestamp: now,
			Device:    "disk0",
		}},
		Nets: []rpcSchema.NetReport{{
			Timestamp: now,
			Ethernet:  "eth0",
		}},
		Containers: []rpcSchema.ContainerReport{{
			Timestamp:   now,
			ContainerID: "abc123",
			Name:        "app",
			Image:       "nginx:1.25",
			Network:     "bridge",
		}},
		Images: []rpcSchema.ImageReport{{
			Timestamp: now,
			ImageID:   "img123",
			Name:      "nginx",
			Tag:       "1.25",
		}},
		Networks: []rpcSchema.NetworkReport{{
			Timestamp: now,
			NetworkID: "net123",
			Name:      "bridge",
		}},
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	counts := map[string]struct {
		model interface{}
		want  int64
	}{
		"host":      {new(model.MonitorHost), 1},
		"cpu":       {new(model.MonitorCPU), 1},
		"memory":    {new(model.MonitorMemory), 1},
		"disk":      {new(model.MonitorDisk), 1},
		"net":       {new(model.MonitorNet), 1},
		"docker":    {new(model.MonitorDocker), 1},
		"container": {new(model.MonitorContainer), 1},
		"image":     {new(model.MonitorImage), 1},
		"network":   {new(model.MonitorNetwork), 1},
	}
	for name, tc := range counts {
		var got int64
		if err := db.Model(tc.model).Where("agent_id = ?", "agent-a").Count(&got).Error; err != nil {
			t.Fatalf("count %s: %v", name, err)
		}
		if got != tc.want {
			t.Fatalf("count %s = %d, want %d", name, got, tc.want)
		}
	}

	var storedCPU model.MonitorCPU
	if err := db.Where("agent_id = ?", "agent-a").First(&storedCPU).Error; err != nil {
		t.Fatalf("load stored cpu: %v", err)
	}
	if storedCPU.CPUCount != 8 {
		t.Fatalf("stored cpu count = %d, want 8", storedCPU.CPUCount)
	}

	// 容器网络落库，镜像「使用中」数量按本批容器引用计算。
	var storedContainer model.MonitorContainer
	if err := db.Where("agent_id = ?", "agent-a").First(&storedContainer).Error; err != nil {
		t.Fatalf("load stored container: %v", err)
	}
	if storedContainer.Network != "bridge" {
		t.Fatalf("stored container network = %q, want bridge", storedContainer.Network)
	}
	var storedImage model.MonitorImage
	if err := db.Where("agent_id = ?", "agent-a").First(&storedImage).Error; err != nil {
		t.Fatalf("load stored image: %v", err)
	}
	if storedImage.Number != 1 {
		t.Fatalf("stored image number = %d, want 1", storedImage.Number)
	}
}

// 连接数快照必须按 Agent 落库，且时间戳为零的批次（旧版 Agent 未上报该字段）
// 不得写入空点，否则趋势图会出现从 0 开始的假跌。
func TestStorePersistsNetConnAndSkipsZeroTimestamp(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db, "")
	now := time.Now()

	if err := svc.Store(rpcSchema.MonitorReportArgs{
		AgentID: "agent-a",
		NetConn: rpcSchema.NetConnReport{
			Timestamp:   now,
			Total:       52,
			Established: 31,
			TimeWait:    12,
			Listen:      6,
			CloseWait:   3,
		},
	}); err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	var rows []model.MonitorNetConn
	if err := db.Where("agent_id = ?", "agent-a").Find(&rows).Error; err != nil {
		t.Fatalf("find net conns: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	if rows[0].Total != 52 || rows[0].Established != 31 || rows[0].TimeWait != 12 ||
		rows[0].Listen != 6 || rows[0].CloseWait != 3 {
		t.Fatalf("stored net conn = %+v, want total 52 / established 31 / time_wait 12 / listen 6 / close_wait 3", rows[0])
	}

	// 零值时间戳的批次不应写入新行。
	if err := svc.Store(rpcSchema.MonitorReportArgs{AgentID: "agent-a"}); err != nil {
		t.Fatalf("Store zero timestamp returned error: %v", err)
	}
	var after int64
	if err := db.Model(&model.MonitorNetConn{}).Where("agent_id = ?", "agent-a").Count(&after).Error; err != nil {
		t.Fatalf("count net conns: %v", err)
	}
	if after != 1 {
		t.Fatalf("net conn rows = %d after zero-timestamp batch, want 1", after)
	}
}
