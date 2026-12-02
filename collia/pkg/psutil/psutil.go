// Package psutil
// Date: 2024/06/10 18:58:51
// Author: Amu
// Description:
package psutil

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/common"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type DiskInfo struct {
	Total   uint64
	Percent float64
	Used    uint64
}

type NetIO struct {
	Recv uint64 `json:"recv"`
	Send uint64 `json:"send"`
}

// TCPConnStat 是本机 TCP 连接的按状态计数。
// Total 统计全部状态（含 LISTEN 与 TIME_WAIT），其余字段只统计对应状态。
type TCPConnStat struct {
	Total       int `json:"total"`
	Established int `json:"established"`
	TimeWait    int `json:"time_wait"`
	Listen      int `json:"listen"`
	CloseWait   int `json:"close_wait"`
}

type DiskIO struct {
	Read  uint64 `json:"read"`
	Write uint64 `json:"write"`
}

type SystemInfo struct {
	Uptime          string
	Hostname        string
	Os              string
	Platform        string
	PlatformVersion string
	KernelVersion   string
	KernelArch      string
}

func GetMemInfo() (float64, uint64, uint64, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})
	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return 0.0, 0, 0, err
	}
	return v.UsedPercent, v.Total, v.Used, nil
}

func GetCPUPercent() (float64, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})
	totalPercent, err := cpu.PercentWithContext(ctx, 3*time.Second, false)
	if err != nil {
		return 0.0, err
	}
	if len(totalPercent) == 0 {
		return 0.0, fmt.Errorf("cpu percent result is empty")
	}
	return totalPercent[0], nil
}

// GetCPUCount 返回逻辑核数（含超线程），用于指标值补足「· N 核」上下文。
func GetCPUCount() (int, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})
	count, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return 0, err
	}
	if count <= 0 {
		return 0, fmt.Errorf("cpu count result is empty")
	}
	return count, nil
}

func GetDiskInfo(devices map[string]struct{}) (map[string]DiskInfo, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})
	diskMap := make(map[string]DiskInfo)
	infos, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return diskMap, err
	}
	for _, info := range infos {
		usedInfo, err := disk.UsageWithContext(ctx, info.Mountpoint)
		if usedInfo == nil {
			slog.Error("get disk usage err", "err", err)
			continue
		}
		dev := strings.Split(info.Device, "/")[len(strings.Split(info.Device, "/"))-1]
		if _, ok := devices[dev]; !ok {
			continue
		}
		diskMap[dev] = DiskInfo{
			Total:   usedInfo.Total,
			Percent: usedInfo.UsedPercent,
			Used:    usedInfo.Used,
		}
	}
	return diskMap, nil
}

// GetTCPConnections 统计本机 TCP socket 的连接数并按状态分类。
//
// 用 "tcp" 而非 "tcp4"/"tcp6"：kind 参数在后两者上按协议族过滤，
// 只取 "tcp" 才能同时覆盖 IPv4 与 IPv6 的连接。
// 某些平台（如容器内缺少 /proc 权限）会返回部分或空结果，此时不视为错误，
// 由调用方按 0 上报，避免连接数采集失败拖垮整批监控数据。
func GetTCPConnections() (TCPConnStat, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})

	var stat TCPConnStat
	list, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return stat, err
	}
	stat.Total = len(list)
	// gopsutil 的状态字符串为全大写常量（ESTABLISHED / TIME_WAIT / …），
	// 各平台实现统一，直接比较即可。
	for _, conn := range list {
		switch conn.Status {
		case "ESTABLISHED":
			stat.Established++
		case "TIME_WAIT":
			stat.TimeWait++
		case "LISTEN":
			stat.Listen++
		case "CLOSE_WAIT":
			stat.CloseWait++
		}
	}
	return stat, nil
}

func GetDiskIO(devices map[string]struct{}) (map[string]DiskIO, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})
	diskMap := make(map[string]DiskIO)
	// 实现磁盘IO的获取逻辑
	var names []string
	for k := range devices {
		names = append(names, k)
	}
	stat, err := disk.IOCountersWithContext(ctx, names...)
	if err != nil {
		slog.Error("get disk io err", "err", err)
		return diskMap, err
	}
	// 将获取到的磁盘IO信息填充到map中
	for k, v := range stat {
		if _, ok := devices[k]; !ok {
			continue
		}
		diskMap[k] = DiskIO{
			Read:  v.ReadBytes,
			Write: v.WriteBytes,
		}
	}
	return diskMap, nil
}

func GetNetworkIO(eth map[string]struct{}) (result map[string]NetIO, err error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})

	netMap := make(map[string]NetIO)
	defer func() {
		if r := recover(); r != nil {
			result = netMap
			err = fmt.Errorf("get network io panic: %v", r)
		}
	}()
	IOCountersStat, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		slog.Error("get network io err", "err", err)
		return netMap, err
	}
	for _, stat := range IOCountersStat {
		if _, ok := eth[stat.Name]; !ok {
			continue
		}
		netMap[stat.Name] = NetIO{
			Recv: stat.BytesRecv,
			Send: stat.BytesSent,
		}
	}
	return netMap, nil
}

// GetSystemInfo 获取系统信息
func GetSystemInfo() (*SystemInfo, error) {
	ctx := context.WithValue(context.Background(), common.EnvKey, common.EnvMap{})

	info, err := host.InfoWithContext(ctx)
	if err != nil {
		return nil, err
	}
	bootTime := int64(info.BootTime)
	if info.BootTime > math.MaxInt64 {
		bootTime = math.MaxInt64
	}
	systemInfo := &SystemInfo{
		Uptime:          time.Unix(bootTime, 0).Local().Format("2006-01-02 15:04:05"),
		Hostname:        info.Hostname,
		Os:              info.OS,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		KernelArch:      info.KernelArch,
	}
	return systemInfo, nil
}
