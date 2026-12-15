// Package task
package task

import (
	"errors"
	"fmt"
	"log/slog"

	"collia/pkg/psutil"
)

// 采集函数变量化，便于单元测试注入故障与确定性数据；生产路径仍直连 psutil。
var (
	getSystemInfo = psutil.GetSystemInfo
	getCPUPercent = psutil.GetCPUPercent
	getCPUCount   = psutil.GetCPUCount
	getMemInfo    = psutil.GetMemInfo
	getDiskInfo   = psutil.GetDiskInfo
	getDiskIO     = psutil.GetDiskIO
	getNetworkIO  = psutil.GetNetworkIO
)

func (a *Task) HostTask() (*HostReport, error) {
	info, err := getSystemInfo()
	if err != nil {
		return nil, err
	}
	return &HostReport{
		Uptime:          info.Uptime,
		Hostname:        info.Hostname,
		Os:              info.Os,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		KernelArch:      info.KernelArch,
	}, nil
}

func (a *Task) CPUTask() (*CPUReport, error) {
	cpuPercent, err := getCPUPercent()
	if err != nil {
		return nil, err
	}
	// 核数只作为指标值的上下文补充，采集失败不影响百分比上报。
	cpuCount, countErr := getCPUCount()
	if countErr != nil {
		cpuCount = 0
	}
	return &CPUReport{CPUPercent: cpuPercent, CPUCount: cpuCount}, nil
}

func (a *Task) MemoryTask() (*MemoryReport, error) {
	memPercent, memTotal, memUsed, err := getMemInfo()
	if err != nil {
		return nil, err
	}
	return &MemoryReport{
		MemPercent: memPercent,
		MemTotal:   float64(memTotal),
		MemUsed:    float64(memUsed),
	}, nil
}

func (a *Task) DiskTask() ([]*DiskReport, error) {
	diskInfo, infoErr := getDiskInfo(a.devices)
	diskIOMap, ioErr := getDiskIO(a.devices)
	var reports []*DiskReport
	interval := a.safeInterval()

	for device, info := range diskInfo {
		r := &DiskReport{
			Device:      device,
			DiskPercent: info.Percent,
			DiskTotal:   float64(info.Total),
			DiskUsed:    float64(info.Used),
		}
		for dev, state := range diskIOMap {
			if dev == device {
				if latestReadBytes, ok := a.cache.Get(LatestDiskReadKey + device); ok {
					r.DiskRead = float64((state.Read - latestReadBytes.(uint64)) / interval)
					a.cache.Set(LatestDiskReadKey+device, state.Read, 0)
				} else {
					a.cache.Set(LatestDiskReadKey+device, state.Read, 0)
					r.DiskRead = 0
				}
				if latestWriteBytes, ok := a.cache.Get(LatestDisKWriteKey + device); ok {
					r.DiskWrite = float64((state.Write - latestWriteBytes.(uint64)) / interval)
					a.cache.Set(LatestDisKWriteKey+device, state.Write, 0)
				} else {
					a.cache.Set(LatestDisKWriteKey+device, state.Write, 0)
					r.DiskWrite = 0
				}
			}
		}
		reports = append(reports, r)
	}
	return reports, errors.Join(infoErr, ioErr)
}

func (a *Task) NetTask() ([]*NetReport, error) {
	netMap, err := getNetworkIO(a.ethernet)
	var reports []*NetReport
	interval := a.safeInterval()
	for eth, info := range netMap {
		r := &NetReport{Ethernet: eth}
		if LatestNetReceiveBytes, ok := a.cache.Get(LatestNetReceiveKey + eth); ok {
			r.NetRecv = float64((info.Recv - LatestNetReceiveBytes.(uint64)) / interval)
			a.cache.Set(LatestNetReceiveKey+eth, info.Recv, 0)
		} else {
			a.cache.Set(LatestNetReceiveKey+eth, info.Recv, 0)
			r.NetRecv = 0
		}
		if LatestNetSendBytes, ok := a.cache.Get(LatestNetSendKey + eth); ok {
			r.NetSend = float64((info.Send - LatestNetSendBytes.(uint64)) / interval)
			a.cache.Set(LatestNetSendKey+eth, info.Send, 0)
		} else {
			a.cache.Set(LatestNetSendKey+eth, info.Send, 0)
			r.NetSend = 0
		}
		reports = append(reports, r)
	}
	if err != nil {
		return reports, fmt.Errorf("network io: %w", err)
	}
	return reports, nil
}

// collectTCPConnections 是连接数采集的间接层，仅用于测试替换；
// 生产路径始终指向 psutil.GetTCPConnections。
var collectTCPConnections = psutil.GetTCPConnections

// NetConnTask 采集本机 TCP 连接数并按状态分类。
//
// 连接数采集失败时返回 nil 且不返回错误：连接数只是辅助指标，不应因为它
// 拖垮整批监控数据，但也不能退化成零值快照上报——零值带的是真实时间戳，
// 会让趋势线掉到 0 再弹回，看起来像「连接数归零」。返回 nil 后上层组装
// 时跳过 NetConn，服务端按零值时间戳丢弃该条，趋势里不会出现假点。
func (a *Task) NetConnTask() *NetConnReport {
	stat, err := collectTCPConnections()
	if err != nil {
		slog.Warn("collect tcp connections failed, skip this sample", "err", err)
		return nil
	}
	return &NetConnReport{
		Total:       stat.Total,
		Established: stat.Established,
		TimeWait:    stat.TimeWait,
		Listen:      stat.Listen,
		CloseWait:   stat.CloseWait,
	}
}

// safeInterval returns the configured interval as uint64, defaulting to 1
// second when it is zero or negative to avoid divide-by-zero and overflow.
func (a *Task) safeInterval() uint64 {
	if a.interval <= 0 {
		return 1
	}
	return uint64(a.interval)
}
