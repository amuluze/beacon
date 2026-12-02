// Package psutil
// Date: 2024/06/10 18:59:19
// Author: Amu
// Description:
package psutil

import (
	"testing"

	gnet "github.com/shirou/gopsutil/v3/net"
)

func TestGetCPUPercent(t *testing.T) {
	cpuPercent, err := GetCPUPercent()
	t.Log(cpuPercent, err)
}

func TestGetCPUCount(t *testing.T) {
	count, err := GetCPUCount()
	if err != nil {
		t.Fatalf("GetCPUCount: %v", err)
	}
	if count <= 0 {
		t.Fatalf("GetCPUCount = %d, want > 0", count)
	}
}

func TestGetMemInfo(t *testing.T) {
	memPercent, total, used, err := GetMemInfo()
	t.Log(memPercent, total, used, err)
}

func TestGetDiskPercent(t *testing.T) {
	devices := map[string]struct{}{"vda3": {}}
	diskMap, err := GetDiskInfo(devices)
	t.Log(diskMap, err)
}

func TestGetNetworkPercent(t *testing.T) {
	eth := map[string]struct{}{"eth0": {}}
	netMap, err := GetNetworkIO(eth)
	t.Log(netMap, err)
}

func TestGetDiskIO(t *testing.T) {
	devices := map[string]struct{}{"vda3": {}}
	diskMap, err := GetDiskIO(devices)
	t.Log(diskMap, err)
}

// 连接数采集在容器、无 /proc 权限等环境下可能返回空结果但不报错，
// 因此这里只验证不变量：各状态计数非负，且都不超过总数。
func TestGetTCPConnectionsInvariants(t *testing.T) {
	stat, err := GetTCPConnections()
	if err != nil {
		t.Skipf("tcp connections unavailable in this environment: %v", err)
	}
	if stat.Total < 0 {
		t.Fatalf("Total = %d, want >= 0", stat.Total)
	}
	counts := map[string]int{
		"Established": stat.Established,
		"TimeWait":    stat.TimeWait,
		"Listen":      stat.Listen,
		"CloseWait":   stat.CloseWait,
	}
	for name, count := range counts {
		if count < 0 {
			t.Fatalf("%s = %d, want >= 0", name, count)
		}
		if count > stat.Total {
			t.Fatalf("%s = %d exceeds Total = %d", name, count, stat.Total)
		}
	}
	t.Logf("tcp connections: %+v", stat)
}

func TestAggregateTCPConnections(t *testing.T) {
	list := []gnet.ConnectionStat{
		{Status: "ESTABLISHED"},
		{Status: "ESTABLISHED"},
		{Status: "TIME_WAIT"},
		{Status: "LISTEN"},
		{Status: "CLOSE_WAIT"},
		{Status: "SYN_SENT"},
	}
	want := TCPConnStat{Total: 6, Established: 2, TimeWait: 1, Listen: 1, CloseWait: 1}
	if got := aggregateTCPConnections(list); got != want {
		t.Fatalf("aggregateTCPConnections() = %+v, want %+v", got, want)
	}
	if got := aggregateTCPConnections(nil); got != (TCPConnStat{}) {
		t.Fatalf("aggregateTCPConnections(nil) = %+v, want zero", got)
	}
}
