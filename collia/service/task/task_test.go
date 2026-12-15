package task

import (
	"errors"
	"testing"
	"time"

	"collia/pkg/psutil"

	"github.com/patrickmn/go-cache"
)

func TestSafeIntervalAvoidsZeroDivision(t *testing.T) {
	cases := []struct {
		interval int
		want     uint64
	}{
		{0, 1},
		{-5, 1},
		{1, 1},
		{30, 30},
	}
	for _, tc := range cases {
		a := &Task{interval: tc.interval}
		if got := a.safeInterval(); got != tc.want {
			t.Fatalf("safeInterval(%d) = %d, want %d", tc.interval, got, tc.want)
		}
	}
}

func TestNewTaskInitializesCacheAndFilters(t *testing.T) {
	task := NewTask(30, nil, map[string]struct{}{"vda": {}}, map[string]struct{}{"eth0": {}})
	if task.cache == nil {
		t.Fatal("cache must be initialized")
	}
	if _, ok := task.devices["vda"]; !ok {
		t.Fatalf("devices = %#v", task.devices)
	}
	if _, ok := task.ethernet["eth0"]; !ok {
		t.Fatalf("ethernet = %#v", task.ethernet)
	}
}

func TestCollectionTasksUseInjectedCollectors(t *testing.T) {
	oldSystem, oldCPU, oldCount, oldMem := getSystemInfo, getCPUPercent, getCPUCount, getMemInfo
	t.Cleanup(func() {
		getSystemInfo, getCPUPercent, getCPUCount, getMemInfo = oldSystem, oldCPU, oldCount, oldMem
	})

	getSystemInfo = func() (*psutil.SystemInfo, error) {
		return &psutil.SystemInfo{Uptime: "1d", Hostname: "host-a", Os: "linux", Platform: "debian", PlatformVersion: "12", KernelVersion: "6.1", KernelArch: "x86_64"}, nil
	}
	getCPUPercent = func() (float64, error) { return 12.5, nil }
	getCPUCount = func() (int, error) { return 0, errors.New("count failed") }
	getMemInfo = func() (float64, uint64, uint64, error) { return 55, 100, 55, nil }

	task := &Task{}
	host, err := task.HostTask()
	if err != nil || host.Hostname != "host-a" || host.KernelArch != "x86_64" {
		t.Fatalf("HostTask = %+v, err=%v", host, err)
	}
	cpu, err := task.CPUTask()
	if err != nil || cpu.CPUPercent != 12.5 || cpu.CPUCount != 0 {
		t.Fatalf("CPUTask = %+v, err=%v", cpu, err)
	}
	mem, err := task.MemoryTask()
	if err != nil || mem.MemPercent != 55 || mem.MemTotal != 100 || mem.MemUsed != 55 {
		t.Fatalf("MemoryTask = %+v, err=%v", mem, err)
	}

	getSystemInfo = func() (*psutil.SystemInfo, error) { return nil, errors.New("host failed") }
	if _, err := task.HostTask(); err == nil {
		t.Fatal("HostTask must propagate collector error")
	}
}

func TestDiskAndNetTasksComputeRates(t *testing.T) {
	oldDiskInfo, oldDiskIO, oldNetwork := getDiskInfo, getDiskIO, getNetworkIO
	t.Cleanup(func() { getDiskInfo, getDiskIO, getNetworkIO = oldDiskInfo, oldDiskIO, oldNetwork })

	diskRead := uint64(1000)
	diskWrite := uint64(2000)
	getDiskInfo = func(map[string]struct{}) (map[string]psutil.DiskInfo, error) {
		return map[string]psutil.DiskInfo{"vda": {Total: 100, Used: 30, Percent: 30}}, nil
	}
	getDiskIO = func(map[string]struct{}) (map[string]psutil.DiskIO, error) {
		return map[string]psutil.DiskIO{"vda": {Read: diskRead, Write: diskWrite}}, nil
	}
	recv := uint64(3000)
	send := uint64(4000)
	getNetworkIO = func(map[string]struct{}) (map[string]psutil.NetIO, error) {
		return map[string]psutil.NetIO{"eth0": {Recv: recv, Send: send}}, nil
	}

	task := &Task{interval: 10, cache: cache.New(5*time.Minute, time.Minute)}
	first, err := task.DiskTask()
	if err != nil || len(first) != 1 || first[0].DiskRead != 0 || first[0].DiskWrite != 0 {
		t.Fatalf("first DiskTask = %+v, err=%v", first, err)
	}
	netFirst, err := task.NetTask()
	if err != nil || len(netFirst) != 1 || netFirst[0].NetRecv != 0 || netFirst[0].NetSend != 0 {
		t.Fatalf("first NetTask = %+v, err=%v", netFirst, err)
	}

	diskRead, diskWrite = 1200, 2200
	recv, send = 3200, 4400
	second, err := task.DiskTask()
	if err != nil || second[0].DiskRead != 20 || second[0].DiskWrite != 20 {
		t.Fatalf("second DiskTask = %+v, err=%v", second, err)
	}
	netSecond, err := task.NetTask()
	if err != nil || netSecond[0].NetRecv != 20 || netSecond[0].NetSend != 40 {
		t.Fatalf("second NetTask = %+v, err=%v", netSecond, err)
	}
}

func TestDiskTaskJoinsCollectionErrors(t *testing.T) {
	oldDiskInfo, oldDiskIO := getDiskInfo, getDiskIO
	t.Cleanup(func() { getDiskInfo, getDiskIO = oldDiskInfo, oldDiskIO })

	infoErr := errors.New("disk info failed")
	ioErr := errors.New("disk io failed")
	getDiskInfo = func(map[string]struct{}) (map[string]psutil.DiskInfo, error) { return nil, infoErr }
	getDiskIO = func(map[string]struct{}) (map[string]psutil.DiskIO, error) { return nil, ioErr }

	_, err := (&Task{interval: 10, cache: cache.New(time.Minute, time.Minute)}).DiskTask()
	if !errors.Is(err, infoErr) || !errors.Is(err, ioErr) {
		t.Fatalf("DiskTask error = %v, want both collector errors", err)
	}
}
