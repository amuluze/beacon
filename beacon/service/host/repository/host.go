// Package repository
package repository

import (
	"context"
	"errors"
	"sort"
	"time"

	"beacon/pkg/contextx"
	"beacon/pkg/rpc"
	"beacon/service/model"
	"common/database"
	rpcSchema "common/rpc/schema"

	"github.com/google/wire"
	"gorm.io/gorm"
)

var HostRepoSet = wire.NewSet(NewHostRepo, wire.Bind(new(IHostRepo), new(*HostRepo)))

var _ IHostRepo = (*HostRepo)(nil)

type IHostRepo interface {
	HostInfo(context.Context, rpcSchema.HostInfoArgs) (rpcSchema.HostInfoReply, error)
	CPUInfo(context.Context, rpcSchema.CPUInfoArgs) (rpcSchema.CPUInfoReply, error)
	CPUUsage(context.Context, rpcSchema.CPUUsageArgs) (rpcSchema.CPUUsageReply, error)
	MemInfo(context.Context, rpcSchema.MemoryInfoArgs) (rpcSchema.MemoryInfoReply, error)
	MemUsage(context.Context, rpcSchema.MemoryUsageArgs) (rpcSchema.MemoryUsageReply, error)
	DiskInfo(context.Context, rpcSchema.DiskInfoArgs) (rpcSchema.DiskInfoReply, error)
	DiskUsage(context.Context, rpcSchema.DiskUsageArgs) (rpcSchema.DiskUsageReply, error)
	NetUsage(context.Context, rpcSchema.NetUsageArgs) (rpcSchema.NetUsageReply, error)
	NetConnUsage(context.Context, rpcSchema.NetConnUsageArgs) (rpcSchema.NetConnUsageReply, error)

	FilesSearch(context.Context, rpcSchema.FilesSearchArgs) (rpcSchema.FilesSearchReply, error)
	FileDownload(context.Context, rpcSchema.FileDownloadArgs) (rpcSchema.FileDownloadReply, error)
	FileDelete(context.Context, rpcSchema.FileDeleteArgs) error
	FileCreate(context.Context, rpcSchema.FileCreateArgs) error
	FolderCreate(context.Context, rpcSchema.FolderCreateArgs) error
}

type HostRepo struct {
	RPCClient rpc.Caller
	DB        *database.DB
}

func NewHostRepo(client rpc.Caller, db *database.DB) *HostRepo {
	return &HostRepo{
		RPCClient: client,
		DB:        db,
	}
}

// agentDB returns a scoped DB query filtered by the agent in context.
func (h *HostRepo) agentDB(ctx context.Context) (*gorm.DB, error) {
	agentID, err := contextx.RequireAgentID(ctx)
	if err != nil {
		return nil, err
	}
	return h.DB.Where("agent_id = ?", agentID), nil
}

// ── Monitoring queries (local DB) ──

func (h *HostRepo) HostInfo(ctx context.Context, args rpcSchema.HostInfoArgs) (rpcSchema.HostInfoReply, error) {
	var info model.MonitorHost
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.HostInfoReply{}, err
	}
	if err := db.Model(&model.MonitorHost{}).Order("timestamp desc").First(&info).Error; err != nil {
		return rpcSchema.HostInfoReply{}, err
	}
	return rpcSchema.HostInfoReply{
		Timestamp:       info.Timestamp.Unix(),
		Uptime:          info.Uptime,
		Hostname:        info.Hostname,
		OS:              info.Os,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		KernelArch:      info.KernelArch,
		Freshness:       rpcSchema.ComputeFreshness(info.Timestamp),
	}, nil
}

func (h *HostRepo) CPUInfo(ctx context.Context, args rpcSchema.CPUInfoArgs) (rpcSchema.CPUInfoReply, error) {
	var info model.MonitorCPU
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.CPUInfoReply{}, err
	}
	if err := db.Model(&model.MonitorCPU{}).Order("timestamp desc").First(&info).Error; err != nil {
		return rpcSchema.CPUInfoReply{}, err
	}
	return rpcSchema.CPUInfoReply{
		Percent:   info.CPUPercent,
		CPUCount:  info.CPUCount,
		Timestamp: info.Timestamp.Unix(),
		Freshness: rpcSchema.ComputeFreshness(info.Timestamp),
	}, nil
}

func (h *HostRepo) CPUUsage(ctx context.Context, args rpcSchema.CPUUsageArgs) (rpcSchema.CPUUsageReply, error) {
	var results []model.MonitorCPU
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.CPUUsageReply{}, err
	}
	if err := db.Model(&model.MonitorCPU{}).
		Where("timestamp >= ? AND timestamp <= ?", time.Unix(args.StartTime, 0), time.Unix(args.EndTime, 0)).
		Order("timestamp asc").Find(&results).Error; err != nil {
		return rpcSchema.CPUUsageReply{}, err
	}
	var list []rpcSchema.Usage
	for _, item := range results {
		list = append(list, rpcSchema.Usage{Timestamp: item.Timestamp.Unix(), Value: item.CPUPercent})
	}
	return rpcSchema.CPUUsageReply{Data: list}, nil
}

func (h *HostRepo) MemInfo(ctx context.Context, args rpcSchema.MemoryInfoArgs) (rpcSchema.MemoryInfoReply, error) {
	var info model.MonitorMemory
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.MemoryInfoReply{}, err
	}
	if err := db.Model(&model.MonitorMemory{}).Order("timestamp desc").First(&info).Error; err != nil {
		return rpcSchema.MemoryInfoReply{}, err
	}
	return rpcSchema.MemoryInfoReply{
		Percent:   info.MemPercent,
		Total:     info.MemTotal,
		Used:      info.MemUsed,
		Timestamp: info.Timestamp.Unix(),
		Freshness: rpcSchema.ComputeFreshness(info.Timestamp),
	}, nil
}

func (h *HostRepo) MemUsage(ctx context.Context, args rpcSchema.MemoryUsageArgs) (rpcSchema.MemoryUsageReply, error) {
	var results []model.MonitorMemory
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.MemoryUsageReply{}, err
	}
	if err := db.Model(&model.MonitorMemory{}).
		Where("timestamp >= ? AND timestamp <= ?", time.Unix(args.StartTime, 0), time.Unix(args.EndTime, 0)).
		Order("timestamp asc").Find(&results).Error; err != nil {
		return rpcSchema.MemoryUsageReply{}, err
	}
	var list []rpcSchema.Usage
	for _, item := range results {
		list = append(list, rpcSchema.Usage{Timestamp: item.Timestamp.Unix(), Value: item.MemPercent})
	}
	return rpcSchema.MemoryUsageReply{Data: list}, nil
}

func (h *HostRepo) DiskInfo(ctx context.Context, args rpcSchema.DiskInfoArgs) (rpcSchema.DiskInfoReply, error) {
	var infos []model.MonitorDisk
	agentID, err := contextx.RequireAgentID(ctx)
	if err != nil {
		return rpcSchema.DiskInfoReply{}, err
	}
	latest := h.DB.Model(&model.MonitorDisk{}).
		Where("agent_id = ?", agentID).
		Select("agent_id, device, MAX(timestamp) AS timestamp").
		Group("agent_id, device")
	query := h.DB.Model(&model.MonitorDisk{}).Where("m_disk.agent_id = ?", agentID)
	if err := query.
		Joins("JOIN (?) latest ON latest.agent_id = m_disk.agent_id AND latest.device = m_disk.device AND latest.timestamp = m_disk.timestamp", latest).
		Order("m_disk.device asc").
		Find(&infos).Error; err != nil {
		return rpcSchema.DiskInfoReply{}, err
	}
	var list []rpcSchema.Disk
	var latestTimestamp time.Time
	for _, info := range infos {
		if info.Timestamp.After(latestTimestamp) {
			latestTimestamp = info.Timestamp
		}
		list = append(list, rpcSchema.Disk{
			Timestamp:   info.Timestamp,
			Device:      info.Device,
			DiskPercent: info.DiskPercent,
			DiskTotal:   info.DiskTotal,
			DiskUsed:    info.DiskUsed,
		})
	}
	return rpcSchema.DiskInfoReply{Info: list, Freshness: rpcSchema.ComputeFreshness(latestTimestamp)}, nil
}

func (h *HostRepo) DiskUsage(ctx context.Context, args rpcSchema.DiskUsageArgs) (rpcSchema.DiskUsageReply, error) {
	var results []model.MonitorDisk
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.DiskUsageReply{}, err
	}
	if err := db.Model(&model.MonitorDisk{}).
		Where("timestamp >= ? AND timestamp <= ?", time.Unix(args.StartTime, 0), time.Unix(args.EndTime, 0)).
		Order("timestamp asc").Find(&results).Error; err != nil {
		return rpcSchema.DiskUsageReply{}, err
	}
	ioList := make(map[string][]rpcSchema.DiskIO)
	spaceList := make(map[string][]rpcSchema.Usage)
	for _, item := range results {
		ioList[item.Device] = append(ioList[item.Device], rpcSchema.DiskIO{
			Timestamp: item.Timestamp.Unix(), IORead: item.DiskRead, IOWrite: item.DiskWrite,
		})
		spaceList[item.Device] = append(spaceList[item.Device], rpcSchema.Usage{
			Timestamp: item.Timestamp.Unix(), Value: item.DiskPercent,
		})
	}
	// 设备顺序固定按名称升序，避免 map 遍历随机导致图例与序列色在每次刷新间跳动。
	devices := make([]string, 0, len(ioList))
	for device := range ioList {
		devices = append(devices, device)
	}
	sort.Strings(devices)
	var data []rpcSchema.DiskUsage
	for _, device := range devices {
		data = append(data, rpcSchema.DiskUsage{
			Device: device,
			Data:   ioList[device],
			Space:  spaceList[device],
		})
	}
	return rpcSchema.DiskUsageReply{Usage: data}, nil
}

func (h *HostRepo) NetUsage(ctx context.Context, args rpcSchema.NetUsageArgs) (rpcSchema.NetUsageReply, error) {
	var results []model.MonitorNet
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.NetUsageReply{}, err
	}
	if err := db.Model(&model.MonitorNet{}).
		Where("timestamp >= ? AND timestamp <= ?", time.Unix(args.StartTime, 0), time.Unix(args.EndTime, 0)).
		Order("timestamp asc").Find(&results).Error; err != nil {
		return rpcSchema.NetUsageReply{}, err
	}
	list := make(map[string][]rpcSchema.NetIO)
	for _, item := range results {
		list[item.Ethernet] = append(list[item.Ethernet], rpcSchema.NetIO{
			Timestamp: item.Timestamp.Unix(), BytesSent: item.NetSend, BytesRecv: item.NetRecv,
		})
	}
	// 设备顺序固定按名称升序，避免 map 遍历随机导致网络卡图例与序列色跳动。
	ethernets := make([]string, 0, len(list))
	for eth := range list {
		ethernets = append(ethernets, eth)
	}
	sort.Strings(ethernets)
	var data []rpcSchema.NetUsage
	for _, eth := range ethernets {
		data = append(data, rpcSchema.NetUsage{Ethernet: eth, Data: list[eth]})
	}
	return rpcSchema.NetUsageReply{Usage: data}, nil
}

// NetConnUsage 返回指定时间窗内的 TCP 连接数序列。
// 连接数按主机统计，因此没有 ethernet 维度，直接按时间升序返回点列。
func (h *HostRepo) NetConnUsage(ctx context.Context, args rpcSchema.NetConnUsageArgs) (rpcSchema.NetConnUsageReply, error) {
	var results []model.MonitorNetConn
	db, err := h.agentDB(ctx)
	if err != nil {
		return rpcSchema.NetConnUsageReply{}, err
	}
	if err := db.Model(&model.MonitorNetConn{}).
		Where("timestamp >= ? AND timestamp <= ?", time.Unix(args.StartTime, 0), time.Unix(args.EndTime, 0)).
		Order("timestamp asc").Find(&results).Error; err != nil {
		return rpcSchema.NetConnUsageReply{}, err
	}
	points := make([]rpcSchema.NetConnPoint, 0, len(results))
	for _, item := range results {
		points = append(points, rpcSchema.NetConnPoint{
			Timestamp:   item.Timestamp.Unix(),
			Total:       item.Total,
			Established: item.Established,
			TimeWait:    item.TimeWait,
			Listen:      item.Listen,
			CloseWait:   item.CloseWait,
		})
	}
	reply := rpcSchema.NetConnUsageReply{Points: points}
	// 查询窗口之外的最新样本用于过期态展示：Agent 停止上报后窗口会变空，
	// 但过期面板仍应显示最后一次连接数快照和它的新鲜度。
	latestDB, err := h.agentDB(ctx)
	if err != nil {
		return reply, err
	}
	var latest model.MonitorNetConn
	if err := latestDB.Model(&model.MonitorNetConn{}).Order("timestamp desc").Take(&latest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return reply, nil
		}
		return reply, err
	}
	reply.Latest = &rpcSchema.NetConnPoint{
		Timestamp:   latest.Timestamp.Unix(),
		Total:       latest.Total,
		Established: latest.Established,
		TimeWait:    latest.TimeWait,
		Listen:      latest.Listen,
		CloseWait:   latest.CloseWait,
	}
	reply.Freshness = rpcSchema.ComputeFreshness(latest.Timestamp)
	return reply, nil
}

// ── Operational commands (RPC to Agent) ──
func (h *HostRepo) FilesSearch(ctx context.Context, args rpcSchema.FilesSearchArgs) (rpcSchema.FilesSearchReply, error) {
	var reply rpcSchema.FilesSearchReply
	err := h.RPCClient.Call(ctx, "FilesSearch", args, &reply)
	return reply, err
}

func (h *HostRepo) FileDownload(ctx context.Context, args rpcSchema.FileDownloadArgs) (rpcSchema.FileDownloadReply, error) {
	var reply rpcSchema.FileDownloadReply
	err := h.RPCClient.Call(ctx, "FileDownload", args, &reply)
	return reply, err
}

func (h *HostRepo) FileDelete(ctx context.Context, args rpcSchema.FileDeleteArgs) error {
	var reply rpcSchema.FileDeleteReply
	return h.RPCClient.Call(ctx, "FileDelete", args, &reply)
}

func (h *HostRepo) FileCreate(ctx context.Context, args rpcSchema.FileCreateArgs) error {
	var reply rpcSchema.FileCreateReply
	return h.RPCClient.Call(ctx, "FileCreate", args, &reply)
}

func (h *HostRepo) FolderCreate(ctx context.Context, args rpcSchema.FolderCreateArgs) error {
	var reply rpcSchema.FolderCreateReply
	return h.RPCClient.Call(ctx, "FolderCreate", args, &reply)
}
