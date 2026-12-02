package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"beacon/pkg/contextx"
	"beacon/service/model"
	"common/database"
	rpcSchema "common/rpc/schema"
)

func TestNetUsageReturnsDBError(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	if err := db.AutoMigrate(new(model.MonitorNet)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	db.Close()

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	if _, err := repo.NetUsage(ctx, rpcSchema.NetUsageArgs{}); err == nil {
		t.Fatal("expected db error")
	}
}

func TestHostInfoRequiresAgentID(t *testing.T) {
	repo := &HostRepo{}
	if _, err := repo.HostInfo(context.Background(), rpcSchema.HostInfoArgs{}); !errors.Is(err, contextx.ErrAgentIDRequired) {
		t.Fatalf("error = %v, want ErrAgentIDRequired", err)
	}
}

func TestHostInfoMarksStaleData(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorHost)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	old := time.Now().Add(-3 * time.Minute)
	if err := db.Create(&model.MonitorHost{AgentID: "agent-a", Timestamp: old, Hostname: "host-a"}).Error; err != nil {
		t.Fatalf("create host: %v", err)
	}

	repo := &HostRepo{DB: db}
	reply, err := repo.HostInfo(contextx.NewAgentID(context.Background(), "agent-a"), rpcSchema.HostInfoArgs{})
	if err != nil {
		t.Fatalf("HostInfo returned error: %v", err)
	}
	if !reply.Freshness.Stale || !reply.Freshness.Degraded {
		t.Fatalf("freshness = %+v, want stale degraded data", reply.Freshness)
	}
}

func TestCPUAndMemInfoReturnLatestSampleTimestampForSelectedAgent(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorCPU), new(model.MonitorMemory)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	latest := time.Now().Add(-time.Minute).Truncate(time.Second)
	older := latest.Add(-time.Minute)
	if err := db.Create(&[]model.MonitorCPU{
		{AgentID: "agent-a", Timestamp: older, CPUPercent: 10},
		{AgentID: "agent-a", Timestamp: latest, CPUPercent: 20, CPUCount: 16},
		{AgentID: "agent-b", Timestamp: latest.Add(time.Minute), CPUPercent: 90},
	}).Error; err != nil {
		t.Fatalf("create CPU samples: %v", err)
	}
	if err := db.Create(&[]model.MonitorMemory{
		{AgentID: "agent-a", Timestamp: older, MemPercent: 30},
		{AgentID: "agent-a", Timestamp: latest, MemPercent: 40},
		{AgentID: "agent-b", Timestamp: latest.Add(time.Minute), MemPercent: 90},
	}).Error; err != nil {
		t.Fatalf("create memory samples: %v", err)
	}

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	cpuReply, err := repo.CPUInfo(ctx, rpcSchema.CPUInfoArgs{})
	if err != nil {
		t.Fatalf("CPUInfo returned error: %v", err)
	}
	if cpuReply.Timestamp != latest.Unix() || cpuReply.Freshness.CollectedAt != latest.Unix() {
		t.Fatalf("CPU timestamps = (%d, %d), want %d", cpuReply.Timestamp, cpuReply.Freshness.CollectedAt, latest.Unix())
	}
	if cpuReply.CPUCount != 16 {
		t.Fatalf("CPU count = %d, want 16", cpuReply.CPUCount)
	}

	memReply, err := repo.MemInfo(ctx, rpcSchema.MemoryInfoArgs{})
	if err != nil {
		t.Fatalf("MemInfo returned error: %v", err)
	}
	if memReply.Timestamp != latest.Unix() || memReply.Freshness.CollectedAt != latest.Unix() {
		t.Fatalf("memory timestamps = (%d, %d), want %d", memReply.Timestamp, memReply.Freshness.CollectedAt, latest.Unix())
	}
}

func TestUsageQueriesRespectClosedTimeWindow(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(
		new(model.MonitorCPU),
		new(model.MonitorMemory),
		new(model.MonitorDisk),
		new(model.MonitorNet),
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	start := time.Unix(1_000, 0)
	middle := time.Unix(1_100, 0)
	end := time.Unix(1_200, 0)
	after := time.Unix(1_300, 0)
	timestamps := []time.Time{start, middle, end, after}
	for index, timestamp := range timestamps {
		if err := db.Create(&model.MonitorCPU{AgentID: "agent-a", Timestamp: timestamp, CPUPercent: float64(index)}).Error; err != nil {
			t.Fatalf("create CPU sample: %v", err)
		}
		if err := db.Create(&model.MonitorMemory{AgentID: "agent-a", Timestamp: timestamp, MemPercent: float64(index)}).Error; err != nil {
			t.Fatalf("create memory sample: %v", err)
		}
		if err := db.Create(&model.MonitorDisk{AgentID: "agent-a", Timestamp: timestamp, Device: "disk0", DiskRead: float64(index), DiskPercent: float64(index) * 10}).Error; err != nil {
			t.Fatalf("create disk sample: %v", err)
		}
		if err := db.Create(&model.MonitorNet{AgentID: "agent-a", Timestamp: timestamp, Ethernet: "eth0", NetRecv: float64(index)}).Error; err != nil {
			t.Fatalf("create network sample: %v", err)
		}
	}

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	want := []int64{start.Unix(), middle.Unix(), end.Unix()}

	cpuReply, err := repo.CPUUsage(ctx, rpcSchema.CPUUsageArgs{StartTime: start.Unix(), EndTime: end.Unix()})
	if err != nil {
		t.Fatalf("CPUUsage returned error: %v", err)
	}
	assertUsageTimestamps(t, "CPU", want, usageTimestamps(cpuReply.Data))

	memReply, err := repo.MemUsage(ctx, rpcSchema.MemoryUsageArgs{StartTime: start.Unix(), EndTime: end.Unix()})
	if err != nil {
		t.Fatalf("MemUsage returned error: %v", err)
	}
	assertUsageTimestamps(t, "memory", want, usageTimestamps(memReply.Data))

	diskReply, err := repo.DiskUsage(ctx, rpcSchema.DiskUsageArgs{StartTime: start.Unix(), EndTime: end.Unix()})
	if err != nil {
		t.Fatalf("DiskUsage returned error: %v", err)
	}
	if len(diskReply.Usage) != 1 {
		t.Fatalf("len(disk usage) = %d, want 1", len(diskReply.Usage))
	}
	diskTimestamps := make([]int64, 0, len(diskReply.Usage[0].Data))
	for _, item := range diskReply.Usage[0].Data {
		diskTimestamps = append(diskTimestamps, item.Timestamp)
	}
	assertUsageTimestamps(t, "disk", want, diskTimestamps)
	// 同一批样本必须同时产出容量序列，且百分比原样透传不做换算。
	if got := len(diskReply.Usage[0].Space); got != len(want) {
		t.Fatalf("len(disk space) = %d, want %d", got, len(want))
	}
	for index, item := range diskReply.Usage[0].Space {
		if item.Timestamp != want[index] {
			t.Fatalf("disk space timestamp[%d] = %d, want %d", index, item.Timestamp, want[index])
		}
		if item.Value != float64(index)*10 {
			t.Fatalf("disk space value[%d] = %v, want %v", index, item.Value, float64(index)*10)
		}
	}

	netReply, err := repo.NetUsage(ctx, rpcSchema.NetUsageArgs{StartTime: start.Unix(), EndTime: end.Unix()})
	if err != nil {
		t.Fatalf("NetUsage returned error: %v", err)
	}
	if len(netReply.Usage) != 1 {
		t.Fatalf("len(network usage) = %d, want 1", len(netReply.Usage))
	}
	netTimestamps := make([]int64, 0, len(netReply.Usage[0].Data))
	for _, item := range netReply.Usage[0].Data {
		netTimestamps = append(netTimestamps, item.Timestamp)
	}
	assertUsageTimestamps(t, "network", want, netTimestamps)
}

func usageTimestamps(items []rpcSchema.Usage) []int64 {
	timestamps := make([]int64, 0, len(items))
	for _, item := range items {
		timestamps = append(timestamps, item.Timestamp)
	}
	return timestamps
}

func assertUsageTimestamps(t *testing.T, metric string, want, got []int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s timestamps = %v, want %v", metric, got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("%s timestamps = %v, want %v", metric, got, want)
		}
	}
}

func TestDiskInfoReturnsLatestPerDeviceForSelectedAgent(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorDisk)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	now := time.Now()
	rows := []model.MonitorDisk{
		{AgentID: "agent-a", Device: "disk0", Timestamp: now.Add(-time.Minute), DiskPercent: 10},
		{AgentID: "agent-a", Device: "disk0", Timestamp: now, DiskPercent: 20},
		{AgentID: "agent-b", Device: "disk0", Timestamp: now.Add(time.Minute), DiskPercent: 90},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create disks: %v", err)
	}

	repo := &HostRepo{DB: db}
	reply, err := repo.DiskInfo(contextx.NewAgentID(context.Background(), "agent-a"), rpcSchema.DiskInfoArgs{})
	if err != nil {
		t.Fatalf("DiskInfo returned error: %v", err)
	}
	if len(reply.Info) != 1 {
		t.Fatalf("len(reply.Info) = %d, want 1", len(reply.Info))
	}
	if got := reply.Info[0].DiskPercent; got != 20 {
		t.Fatalf("disk percent = %v, want latest selected agent value 20", got)
	}
}

// DiskUsage 的设备顺序必须稳定：旧实现按 map 遍历输出，同一批数据每次
// 返回的次序都可能不同，前端图例与序列色会跟着跳动。
func TestDiskUsageOrdersDevicesDeterministically(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorDisk)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	now := time.Unix(2_000, 0)
	rows := []model.MonitorDisk{
		{AgentID: "agent-a", Device: "sda2", Timestamp: now, DiskPercent: 72.5},
		{AgentID: "agent-a", Device: "sda1", Timestamp: now, DiskPercent: 30},
		{AgentID: "agent-b", Device: "sda3", Timestamp: now, DiskPercent: 95},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create disks: %v", err)
	}

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	reply, err := repo.DiskUsage(ctx, rpcSchema.DiskUsageArgs{StartTime: now.Add(-time.Minute).Unix(), EndTime: now.Unix()})
	if err != nil {
		t.Fatalf("DiskUsage returned error: %v", err)
	}
	// 只保留当前 Agent 的设备，并按名称升序。
	if len(reply.Usage) != 2 {
		t.Fatalf("len(reply.Usage) = %d, want 2", len(reply.Usage))
	}
	if reply.Usage[0].Device != "sda1" || reply.Usage[1].Device != "sda2" {
		t.Fatalf("device order = [%s %s], want [sda1 sda2]", reply.Usage[0].Device, reply.Usage[1].Device)
	}
	if got := reply.Usage[1].Space[0].Value; got != 72.5 {
		t.Fatalf("sda2 space percent = %v, want 72.5", got)
	}
}

// NetUsage 的设备顺序必须稳定：旧实现按 map 遍历输出，多网卡时图例与序列色会跳动。
func TestNetUsageOrdersEthernetsDeterministically(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorNet)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	now := time.Unix(2_000, 0)
	rows := []model.MonitorNet{
		{AgentID: "agent-a", Ethernet: "eth1", Timestamp: now, NetRecv: 1},
		{AgentID: "agent-a", Ethernet: "eth0", Timestamp: now, NetRecv: 2},
		{AgentID: "agent-b", Ethernet: "eth2", Timestamp: now, NetRecv: 3},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create nets: %v", err)
	}

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	reply, err := repo.NetUsage(ctx, rpcSchema.NetUsageArgs{
		StartTime: now.Add(-time.Minute).Unix(),
		EndTime:   now.Unix(),
	})
	if err != nil {
		t.Fatalf("NetUsage returned error: %v", err)
	}
	if len(reply.Usage) != 2 {
		t.Fatalf("len(reply.Usage) = %d, want 2", len(reply.Usage))
	}
	if reply.Usage[0].Ethernet != "eth0" || reply.Usage[1].Ethernet != "eth1" {
		t.Fatalf("ethernet order = [%s %s], want [eth0 eth1]", reply.Usage[0].Ethernet, reply.Usage[1].Ethernet)
	}
}

// NetConnUsage 只返回当前 Agent 的连接数快照，并按时间升序排列；
// 连接数没有网卡维度，因此不做 Ethernet 分组。
func TestNetConnUsageFiltersAgentAndOrdersByTime(t *testing.T) {
	db, err := database.NewDB(database.WithDBName(filepath.Join(t.TempDir(), "probe")))
	if err != nil {
		t.Fatalf("new db: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.AutoMigrate(new(model.MonitorNetConn)); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	now := time.Unix(3_000, 0)
	rows := []model.MonitorNetConn{
		{AgentID: "agent-a", Timestamp: now, Total: 90, Established: 50, TimeWait: 20, Listen: 10, CloseWait: 5},
		{AgentID: "agent-a", Timestamp: now.Add(-time.Minute), Total: 80, Established: 40, TimeWait: 15, Listen: 8, CloseWait: 4},
		{AgentID: "agent-a", Timestamp: now.Add(-10 * time.Minute), Total: 70, Established: 30, TimeWait: 9, Listen: 4, CloseWait: 1},
		{AgentID: "agent-b", Timestamp: now, Total: 999, Established: 999},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create net conns: %v", err)
	}

	repo := &HostRepo{DB: db}
	ctx := contextx.NewAgentID(context.Background(), "agent-a")
	reply, err := repo.NetConnUsage(ctx, rpcSchema.NetConnUsageArgs{
		StartTime: now.Add(-5 * time.Minute).Unix(),
		EndTime:   now.Unix(),
	})
	if err != nil {
		t.Fatalf("NetConnUsage returned error: %v", err)
	}
	if len(reply.Points) != 2 {
		t.Fatalf("len(reply.Points) = %d, want 2", len(reply.Points))
	}
	// 时间升序：先早后晚。
	if reply.Points[0].Total != 80 || reply.Points[1].Total != 90 {
		t.Fatalf("points = [%d %d], want [80 90]", reply.Points[0].Total, reply.Points[1].Total)
	}
	last := reply.Points[1]
	if last.Established != 50 || last.TimeWait != 20 || last.Listen != 10 || last.CloseWait != 5 {
		t.Fatalf("status breakdown = %+v, want established 50 / time_wait 20 / listen 10 / close_wait 5", last)
	}
	// 另一个 Agent 的数据必须被隔离掉。
	for _, p := range reply.Points {
		if p.Total == 999 {
			t.Fatal("agent-b data leaked into agent-a scope")
		}
	}
	// 窗口外的最新样本仍随响应返回，供过期态保留最后值。
	if reply.Latest == nil || reply.Latest.Total != 90 {
		t.Fatalf("latest = %+v, want total 90", reply.Latest)
	}
	if reply.Freshness.CollectedAt != now.Unix() {
		t.Fatalf("freshness collected_at = %d, want %d", reply.Freshness.CollectedAt, now.Unix())
	}
}
