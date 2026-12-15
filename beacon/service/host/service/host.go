// Package service
// Date: 2024/3/6 12:53
// Author: Amu
// Description:
package service

import (
	"context"
	"log/slog"
	"time"

	"beacon/service/host/repository"
	"beacon/service/schema"
	rpcSchema "common/rpc/schema"

	"github.com/google/wire"
)

var HostServiceSet = wire.NewSet(NewHostService, wire.Bind(new(IHostService), new(*HostService)))

var _ IHostService = (*HostService)(nil)

type IHostService interface {
	HostInfo(context.Context) (schema.HostInfoReply, error)
	CPUInfo(context.Context) (schema.CPUInfoReply, error)
	CPUUsage(context.Context, schema.CPUUsageArgs) (schema.CPUUsageReply, error)
	MemInfo(context.Context) (schema.MemoryInfoReply, error)
	MemUsage(context.Context, schema.MemoryUsageArgs) (schema.MemoryUsageReply, error)
	DiskInfo(context.Context) (schema.DiskInfoReply, error)
	DiskUsage(context.Context, schema.DiskUsageArgs) (schema.DiskUsageReply, error)
	NetUsage(context.Context, schema.NetworkUsageArgs) (schema.NetworkUsageReply, error)
	NetConnUsage(context.Context, schema.NetConnUsageArgs) (schema.NetConnUsageReply, error)

	FilesSearch(context.Context, schema.FilesSearchArgs) (schema.FilesSearchReply, error)
	FileCreate(context.Context, schema.FileCreateArgs) error
	FileDelete(context.Context, schema.FileDeleteArgs) error
	FileDownload(context.Context, schema.FileDownloadArgs) (schema.FileDownloadReply, error)
	FolderCreate(context.Context, schema.FolderCreateArgs) error
}

type HostService struct {
	HostRepo         repository.IHostRepo
	stalenessSeconds int64
}

func NewHostService(hostRepo repository.IHostRepo, stalenessSeconds ...int64) *HostService {
	ss := int64(300) // default 5 minutes
	if len(stalenessSeconds) > 0 {
		ss = stalenessSeconds[0]
	}
	return &HostService{HostRepo: hostRepo, stalenessSeconds: ss}
}

func mapFreshness(f rpcSchema.Freshness) schema.Freshness {
	return schema.Freshness{
		CollectedAt: f.CollectedAt,
		AgeSeconds:  f.AgeSeconds,
		Stale:       f.Stale,
		Degraded:    f.Degraded,
	}
}

func (h *HostService) HostInfo(ctx context.Context) (schema.HostInfoReply, error) {
	var reply schema.HostInfoReply
	info, err := h.HostRepo.HostInfo(ctx, rpcSchema.HostInfoArgs{})
	if err != nil {
		return reply, err
	}
	reply.Timestamp = info.Timestamp
	reply.Hostname = info.Hostname
	reply.Uptime = info.Uptime
	reply.KernelArch = info.KernelArch
	reply.KernelVersion = info.KernelVersion
	reply.PlatformVersion = info.PlatformVersion
	reply.Platform = info.Platform
	reply.OS = info.OS
	reply.Freshness = mapFreshness(info.Freshness)
	return reply, err
}

func (h *HostService) CPUInfo(ctx context.Context) (schema.CPUInfoReply, error) {
	var reply schema.CPUInfoReply
	cpuInfo, err := h.HostRepo.CPUInfo(ctx, rpcSchema.CPUInfoArgs{})
	if err != nil {
		return reply, err
	}
	reply.Percent = cpuInfo.Percent
	reply.Cores = cpuInfo.CPUCount
	reply.Timestamp = cpuInfo.Timestamp
	reply.Stale = isStale(cpuInfo.Timestamp, h.stalenessSeconds)
	reply.Freshness = mapFreshness(cpuInfo.Freshness)
	return reply, nil
}

func (h *HostService) CPUUsage(ctx context.Context, args schema.CPUUsageArgs) (schema.CPUUsageReply, error) {
	var reply schema.CPUUsageReply
	if err := schema.ValidateUsageRange(args.StartTime, args.EndTime); err != nil {
		return reply, err
	}
	rpcArgs := rpcSchema.CPUUsageArgs{
		StartTime: args.StartTime,
		EndTime:   args.EndTime,
	}

	rpcReply, err := h.HostRepo.CPUUsage(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	slog.Debug("cpu usage rpc reply", "points", len(rpcReply.Data))
	var list []schema.Usage
	for _, item := range rpcReply.Data {
		list = append(list, schema.Usage{
			Timestamp: item.Timestamp,
			Value:     item.Value,
		})
	}
	reply.Data = list
	return reply, nil
}

func (h *HostService) MemInfo(ctx context.Context) (schema.MemoryInfoReply, error) {
	var reply schema.MemoryInfoReply
	memInfo, err := h.HostRepo.MemInfo(ctx, rpcSchema.MemoryInfoArgs{})
	if err != nil {
		return reply, err
	}
	reply.Used = memInfo.Used
	reply.Total = memInfo.Total
	reply.Percent = memInfo.Percent
	reply.Timestamp = memInfo.Timestamp
	reply.Stale = isStale(memInfo.Timestamp, h.stalenessSeconds)
	reply.Freshness = mapFreshness(memInfo.Freshness)
	return reply, nil
}

func (h *HostService) MemUsage(ctx context.Context, args schema.MemoryUsageArgs) (schema.MemoryUsageReply, error) {
	var reply schema.MemoryUsageReply
	if err := schema.ValidateUsageRange(args.StartTime, args.EndTime); err != nil {
		return reply, err
	}
	rpcArgs := rpcSchema.MemoryUsageArgs{
		StartTime: args.StartTime,
		EndTime:   args.EndTime,
	}
	rpcReply, err := h.HostRepo.MemUsage(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	slog.Debug("memory usage rpc reply", "points", len(rpcReply.Data))
	var list []schema.Usage
	for _, item := range rpcReply.Data {
		list = append(list, schema.Usage{
			Timestamp: item.Timestamp,
			Value:     item.Value,
		})
	}
	reply.Data = list
	return reply, nil
}

func (h *HostService) DiskInfo(ctx context.Context) (schema.DiskInfoReply, error) {
	var reply schema.DiskInfoReply
	rpcReply, err := h.HostRepo.DiskInfo(ctx, rpcSchema.DiskInfoArgs{})
	if err != nil {
		return reply, err
	}
	var list []schema.DiskInfo
	for _, di := range rpcReply.Info {
		list = append(list, schema.DiskInfo{
			Device:    di.Device,
			Percent:   di.DiskPercent,
			Total:     di.DiskTotal,
			Used:      di.DiskUsed,
			Timestamp: di.Timestamp.Unix(),
			Stale:     di.Stale || isStale(di.Timestamp.Unix(), h.stalenessSeconds),
		})
	}
	reply.Info = list
	reply.Freshness = mapFreshness(rpcReply.Freshness)
	return reply, err
}

func (h *HostService) DiskUsage(ctx context.Context, args schema.DiskUsageArgs) (schema.DiskUsageReply, error) {
	var reply schema.DiskUsageReply
	if err := schema.ValidateUsageRange(args.StartTime, args.EndTime); err != nil {
		return reply, err
	}
	rpcArgs := rpcSchema.DiskUsageArgs{
		StartTime: args.StartTime,
		EndTime:   args.EndTime,
	}
	rpcReply, err := h.HostRepo.DiskUsage(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	slog.Debug("disk usage rpc reply", "devices", len(rpcReply.Usage))
	for _, item := range rpcReply.Usage {
		var data []schema.DiskIO
		for _, i := range item.Data {
			data = append(data, schema.DiskIO{
				Timestamp: i.Timestamp,
				IORead:    i.IORead,
				IOWrite:   i.IOWrite,
			})
		}
		var space []schema.Usage
		for _, i := range item.Space {
			space = append(space, schema.Usage{
				Timestamp: i.Timestamp,
				Value:     i.Value,
			})
		}
		reply.Usage = append(reply.Usage, schema.DiskUsage{
			Device: item.Device,
			Data:   data,
			Space:  space,
		})
	}

	return reply, nil
}

func (h *HostService) NetUsage(ctx context.Context, args schema.NetworkUsageArgs) (schema.NetworkUsageReply, error) {
	var reply schema.NetworkUsageReply
	if err := schema.ValidateUsageRange(args.StartTime, args.EndTime); err != nil {
		return reply, err
	}
	rpcArgs := rpcSchema.NetUsageArgs{
		StartTime: args.StartTime,
		EndTime:   args.EndTime,
	}
	rpcReply, err := h.HostRepo.NetUsage(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	slog.Debug("net usage rpc reply", "interfaces", len(rpcReply.Usage))
	for _, item := range rpcReply.Usage {
		var data []schema.NetIO
		for _, i := range item.Data {
			data = append(data, schema.NetIO{
				Timestamp: i.Timestamp,
				BytesSent: i.BytesSent,
				BytesRecv: i.BytesRecv,
			})
		}
		reply.Usage = append(reply.Usage, schema.NetUsage{
			Ethernet: item.Ethernet,
			Data:     data,
		})
	}

	return reply, nil
}

func (h *HostService) NetConnUsage(ctx context.Context, args schema.NetConnUsageArgs) (schema.NetConnUsageReply, error) {
	var reply schema.NetConnUsageReply
	rpcReply, err := h.HostRepo.NetConnUsage(ctx, rpcSchema.NetConnUsageArgs{
		StartTime: args.StartTime,
		EndTime:   args.EndTime,
	})
	if err != nil {
		return reply, err
	}
	points := make([]schema.NetConnPoint, 0, len(rpcReply.Points))
	for _, p := range rpcReply.Points {
		points = append(points, schema.NetConnPoint{
			Timestamp:   p.Timestamp,
			Total:       p.Total,
			Established: p.Established,
			TimeWait:    p.TimeWait,
			Listen:      p.Listen,
			CloseWait:   p.CloseWait,
		})
	}
	reply.Points = points
	if rpcReply.Latest != nil {
		reply.Latest = &schema.NetConnPoint{
			Timestamp:   rpcReply.Latest.Timestamp,
			Total:       rpcReply.Latest.Total,
			Established: rpcReply.Latest.Established,
			TimeWait:    rpcReply.Latest.TimeWait,
			Listen:      rpcReply.Latest.Listen,
			CloseWait:   rpcReply.Latest.CloseWait,
		}
	}
	reply.Freshness = mapFreshness(rpcReply.Freshness)
	return reply, nil
}

func (h *HostService) FilesSearch(ctx context.Context, args schema.FilesSearchArgs) (schema.FilesSearchReply, error) {
	reply := schema.FilesSearchReply{
		Files: make([]schema.FileInfo, 0),
	}
	rpcArgs := rpcSchema.FilesSearchArgs{
		Path: args.Path,
	}
	rpcReply, err := h.HostRepo.FilesSearch(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	for _, file := range rpcReply.Files {
		reply.Files = append(reply.Files, schema.FileInfo{
			Name:    file.Name,
			Size:    file.Size,
			Mode:    file.Mode,
			ModTime: file.ModTime,
			IsDir:   file.IsDir,
		})
	}
	return reply, nil
}

func (h *HostService) FileCreate(ctx context.Context, args schema.FileCreateArgs) error {
	rpcArgs := rpcSchema.FileCreateArgs{
		Path:     args.Path,
		FileName: args.FileName,
	}
	return h.HostRepo.FileCreate(ctx, rpcArgs)
}

func (h *HostService) FileDelete(ctx context.Context, args schema.FileDeleteArgs) error {
	rpcArgs := rpcSchema.FileDeleteArgs{
		Filepath: args.Filepath,
	}
	return h.HostRepo.FileDelete(ctx, rpcArgs)
}

func (h *HostService) FileDownload(ctx context.Context, args schema.FileDownloadArgs) (schema.FileDownloadReply, error) {
	var reply schema.FileDownloadReply
	rpcArgs := rpcSchema.FileDownloadArgs{
		SourceFilePath: args.Filepath,
	}
	rpcReply, err := h.HostRepo.FileDownload(ctx, rpcArgs)
	if err != nil {
		return reply, err
	}
	reply.Filepath = rpcReply.Filepath
	reply.FileName = rpcReply.FileName
	reply.Data = rpcReply.Data
	return reply, nil
}

func (h *HostService) FolderCreate(ctx context.Context, args schema.FolderCreateArgs) error {
	rpcArgs := rpcSchema.FolderCreateArgs{
		Path:       args.Path,
		FolderName: args.FolderName,
	}
	return h.HostRepo.FolderCreate(ctx, rpcArgs)
}

// isStale checks if a timestamp is older than the given staleness threshold.
func isStale(ts int64, stalenessSeconds int64) bool {
	if stalenessSeconds <= 0 {
		return false
	}
	return time.Now().Unix()-ts > stalenessSeconds
}
