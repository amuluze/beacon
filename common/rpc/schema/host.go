// Package schema
package schema

import "time"

// ── Shared data types (used by both report push and Server-side queries) ──

type Usage struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

type Host struct {
	Timestamp       time.Time `json:"timestamp"`
	Uptime          string    `json:"uptime"`
	Hostname        string    `json:"hostname"`
	Os              string    `json:"os"`
	Platform        string    `json:"platform"`
	PlatformVersion string    `json:"platform_version"`
	KernelArch      string    `json:"kernel_arch"`
	KernelVersion   string    `json:"kernel_version"`
}

type CPU struct {
	Timestamp  time.Time `json:"timestamp"`
	CPUPercent float64   `json:"cpu_percent"`
	CPUCount   int       `json:"cpu_count,omitempty"`
}

type Memory struct {
	Timestamp  time.Time `json:"timestamp"`
	MemPercent float64   `json:"mem_percent"`
	MemTotal   float64   `json:"mem_total"`
	MemUsed    float64   `json:"mem_used"`
}

type Disk struct {
	Timestamp   time.Time `json:"timestamp"`
	Stale       bool      `json:"stale"`
	Device      string    `json:"device,omitempty"`
	DiskPercent float64   `json:"disk_percent,omitempty"`
	DiskTotal   float64   `json:"disk_total,omitempty"`
	DiskUsed    float64   `json:"disk_used,omitempty"`
	DiskRead    float64   `json:"disk_read,omitempty"`
	DiskWrite   float64   `json:"disk_write,omitempty"`
}

type DiskIO struct {
	Timestamp int64   `json:"timestamp"`
	IORead    float64 `json:"io_read"`
	IOWrite   float64 `json:"io_write"`
}

// DiskUsage 是单块磁盘在查询窗口内的两条序列：
// Data 为读写速率，Space 为容量占用百分比（Value 取值 0–100）。
type DiskUsage struct {
	Device string   `json:"device"`
	Data   []DiskIO `json:"data"`
	Space  []Usage  `json:"space"`
}

type Net struct {
	Timestamp time.Time `json:"timestamp"`
	Ethernet  string    `json:"ethernet"`
	NetRecv   float64   `json:"net_recv"`
	NetSend   float64   `json:"net_send"`
}

type NetIO struct {
	Timestamp int64   `json:"timestamp"`
	BytesSent float64 `json:"bytes_sent"`
	BytesRecv float64 `json:"bytes_recv"`
}

type NetUsage struct {
	Ethernet string  `json:"ethernet"`
	Data     []NetIO `json:"data"`
}

// ── Query argument/reply types (used by Server-side repository interfaces) ──

type HostInfoArgs struct{}
type HostInfoReply struct {
	Timestamp       int64     `json:"timestamp"`
	Uptime          string    `json:"uptime"`
	Hostname        string    `json:"hostname"`
	OS              string    `json:"os"`
	Platform        string    `json:"platform"`
	PlatformVersion string    `json:"platform_version"`
	KernelVersion   string    `json:"kernel_version"`
	KernelArch      string    `json:"kernel_arch"`
	Freshness       Freshness `json:"freshness"`
}

type CPUInfoArgs struct{}
type CPUInfoReply struct {
	Percent   float64   `json:"percent"`
	CPUCount  int       `json:"cpu_count"`
	Timestamp int64     `json:"timestamp"`
	Stale     bool      `json:"stale"`
	Freshness Freshness `json:"freshness"`
}

type CPUUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type CPUUsageReply struct {
	Data []Usage `json:"data"`
}

type MemoryInfoArgs struct{}
type MemoryInfoReply struct {
	Percent   float64   `json:"percent"`
	Total     float64   `json:"total"`
	Used      float64   `json:"used"`
	Timestamp int64     `json:"timestamp"`
	Stale     bool      `json:"stale"`
	Freshness Freshness `json:"freshness"`
}

type MemoryUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type MemoryUsageReply struct {
	Data []Usage `json:"data"`
}

type DiskInfoArgs struct{}
type DiskInfoReply struct {
	Info      []Disk    `json:"info"`
	Freshness Freshness `json:"freshness"`
}

type DiskUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type DiskUsageReply struct {
	Usage []DiskUsage `json:"usage"`
}

type NetUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type NetUsageReply struct {
	Usage []NetUsage `json:"usage"`
}

// NetConnPoint 是某一时刻的 TCP 连接数快照（按状态分类）。
type NetConnPoint struct {
	Timestamp   int64 `json:"timestamp"`
	Total       int   `json:"total"`
	Established int   `json:"established"`
	TimeWait    int   `json:"time_wait"`
	Listen      int   `json:"listen"`
	CloseWait   int   `json:"close_wait"`
}

type NetConnUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type NetConnUsageReply struct {
	Points []NetConnPoint `json:"points"`
	// Latest 是最新采样，不受查询窗口限制，供过期态保留最后值。
	Latest    *NetConnPoint `json:"latest,omitempty"`
	Freshness Freshness     `json:"freshness"`
}

type ContainerUsageArgs struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}
type ContainerUsageReply struct {
	Names      []string           `json:"names"`
	CPUUsage   map[string][]Usage `json:"cpu_usage"`
	MemUsage   map[string][]Usage `json:"mem_usage"`
	MemPercent map[string][]Usage `json:"mem_percent"`
	Freshness  Freshness          `json:"freshness"`
}
