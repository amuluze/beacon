package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"beacon/service/schema"
	"beacon/service/testutil"
	rpcSchema "common/rpc/schema"
)

func TestHostServiceMapsReadModels(t *testing.T) {
	now := time.Now()
	repo := &testutil.FakeHostRepo{
		HostInfoFn: func(context.Context, rpcSchema.HostInfoArgs) (rpcSchema.HostInfoReply, error) {
			return rpcSchema.HostInfoReply{
				Timestamp: 100, Uptime: "1d", Hostname: "host-a", OS: "linux",
				Platform: "debian", PlatformVersion: "12", KernelVersion: "6.1", KernelArch: "x86_64",
				Freshness: rpcSchema.Freshness{CollectedAt: 100, AgeSeconds: 3, Stale: false, Degraded: true},
			}, nil
		},
		CPUUsageFn: func(context.Context, rpcSchema.CPUUsageArgs) (rpcSchema.CPUUsageReply, error) {
			return rpcSchema.CPUUsageReply{Data: []rpcSchema.Usage{{Timestamp: 10, Value: 12.5}}}, nil
		},
		MemUsageFn: func(context.Context, rpcSchema.MemoryUsageArgs) (rpcSchema.MemoryUsageReply, error) {
			return rpcSchema.MemoryUsageReply{Data: []rpcSchema.Usage{{Timestamp: 11, Value: 34.5}}}, nil
		},
		DiskUsageFn: func(context.Context, rpcSchema.DiskUsageArgs) (rpcSchema.DiskUsageReply, error) {
			return rpcSchema.DiskUsageReply{Usage: []rpcSchema.DiskUsage{{
				Device: "/dev/vda",
				Data:   []rpcSchema.DiskIO{{Timestamp: 12, IORead: 1, IOWrite: 2}},
			}}}, nil
		},
		NetUsageFn: func(context.Context, rpcSchema.NetUsageArgs) (rpcSchema.NetUsageReply, error) {
			return rpcSchema.NetUsageReply{Usage: []rpcSchema.NetUsage{{
				Ethernet: "eth0",
				Data:     []rpcSchema.NetIO{{Timestamp: 13, BytesSent: 3, BytesRecv: 4}},
			}}}, nil
		},
		FilesSearchFn: func(context.Context, rpcSchema.FilesSearchArgs) (rpcSchema.FilesSearchReply, error) {
			return rpcSchema.FilesSearchReply{Files: []rpcSchema.FileInfo{
				{Name: "a.txt", Size: 7, Mode: "-rw-r--r--", ModTime: 14, IsDir: false},
			}}, nil
		},
		FileDownloadFn: func(context.Context, rpcSchema.FileDownloadArgs) (rpcSchema.FileDownloadReply, error) {
			return rpcSchema.FileDownloadReply{Filepath: "/data/a.txt", FileName: "a.txt", Data: []byte("hello")}, nil
		},
	}
	svc := NewHostService(repo, 300)
	ctx := context.Background()

	info, err := svc.HostInfo(ctx)
	if err != nil || info.Hostname != "host-a" || !info.Freshness.Degraded || info.Freshness.AgeSeconds != 3 {
		t.Fatalf("HostInfo = %+v, err=%v", info, err)
	}

	cpu, err := svc.CPUUsage(ctx, schema.CPUUsageArgs{StartTime: 1, EndTime: 20})
	if err != nil || len(cpu.Data) != 1 || cpu.Data[0].Value != 12.5 || cpu.Data[0].Timestamp != 10 {
		t.Fatalf("CPUUsage = %+v, err=%v", cpu, err)
	}

	mem, err := svc.MemUsage(ctx, schema.MemoryUsageArgs{StartTime: 1, EndTime: 20})
	if err != nil || len(mem.Data) != 1 || mem.Data[0].Value != 34.5 {
		t.Fatalf("MemUsage = %+v, err=%v", mem, err)
	}

	disk, err := svc.DiskUsage(ctx, schema.DiskUsageArgs{StartTime: 1, EndTime: 20})
	if err != nil || len(disk.Usage) != 1 || disk.Usage[0].Device != "/dev/vda" ||
		len(disk.Usage[0].Data) != 1 || disk.Usage[0].Data[0].IOWrite != 2 {
		t.Fatalf("DiskUsage = %+v, err=%v", disk, err)
	}

	net, err := svc.NetUsage(ctx, schema.NetworkUsageArgs{StartTime: 1, EndTime: 20})
	if err != nil || len(net.Usage) != 1 || net.Usage[0].Ethernet != "eth0" ||
		len(net.Usage[0].Data) != 1 || net.Usage[0].Data[0].BytesRecv != 4 {
		t.Fatalf("NetUsage = %+v, err=%v", net, err)
	}

	files, err := svc.FilesSearch(ctx, schema.FilesSearchArgs{Path: "/data"})
	if err != nil || len(files.Files) != 1 || files.Files[0].Name != "a.txt" || files.Files[0].Size != 7 {
		t.Fatalf("FilesSearch = %+v, err=%v", files, err)
	}

	download, err := svc.FileDownload(ctx, schema.FileDownloadArgs{Filepath: "/data/a.txt"})
	if err != nil || download.FileName != "a.txt" || string(download.Data) != "hello" {
		t.Fatalf("FileDownload = %+v, err=%v", download, err)
	}

	// 时间戳超过 staleness 阈值时标记 stale。
	old := now.Add(-time.Hour)
	repo.CPUInfoFn = func(context.Context, rpcSchema.CPUInfoArgs) (rpcSchema.CPUInfoReply, error) {
		return rpcSchema.CPUInfoReply{Timestamp: old.Unix(), Percent: 1, CPUCount: 2}, nil
	}
	cpuInfo, err := svc.CPUInfo(ctx)
	if err != nil || !cpuInfo.Stale || cpuInfo.Cores != 2 {
		t.Fatalf("CPUInfo = %+v, err=%v", cpuInfo, err)
	}
}

func TestHostServiceRejectsInvalidTrendRangesBeforeRepoCall(t *testing.T) {
	called := false
	repo := &testutil.FakeHostRepo{
		CPUUsageFn: func(context.Context, rpcSchema.CPUUsageArgs) (rpcSchema.CPUUsageReply, error) {
			called = true
			return rpcSchema.CPUUsageReply{}, nil
		},
		MemUsageFn: func(context.Context, rpcSchema.MemoryUsageArgs) (rpcSchema.MemoryUsageReply, error) {
			called = true
			return rpcSchema.MemoryUsageReply{}, nil
		},
		DiskUsageFn: func(context.Context, rpcSchema.DiskUsageArgs) (rpcSchema.DiskUsageReply, error) {
			called = true
			return rpcSchema.DiskUsageReply{}, nil
		},
		NetUsageFn: func(context.Context, rpcSchema.NetUsageArgs) (rpcSchema.NetUsageReply, error) {
			called = true
			return rpcSchema.NetUsageReply{}, nil
		},
	}
	svc := NewHostService(repo)
	ctx := context.Background()

	if _, err := svc.CPUUsage(ctx, schema.CPUUsageArgs{StartTime: 20, EndTime: 10}); err == nil {
		t.Fatal("CPUUsage reversed range must fail")
	}
	if _, err := svc.MemUsage(ctx, schema.MemoryUsageArgs{StartTime: 20, EndTime: 10}); err == nil {
		t.Fatal("MemUsage reversed range must fail")
	}
	if _, err := svc.DiskUsage(ctx, schema.DiskUsageArgs{StartTime: 20, EndTime: 10}); err == nil {
		t.Fatal("DiskUsage reversed range must fail")
	}
	if _, err := svc.NetUsage(ctx, schema.NetworkUsageArgs{StartTime: 20, EndTime: 10}); err == nil {
		t.Fatal("NetUsage reversed range must fail")
	}
	if called {
		t.Fatal("invalid range must be rejected before repository call")
	}
}

func TestHostServiceDelegatesFileMutations(t *testing.T) {
	var created, deleted, folder bool
	repo := &testutil.FakeHostRepo{
		FileCreateFn: func(_ context.Context, args rpcSchema.FileCreateArgs) error {
			created = args.Path == "/data" && args.FileName == "new.txt"
			return nil
		},
		FileDeleteFn: func(_ context.Context, args rpcSchema.FileDeleteArgs) error {
			deleted = args.Filepath == "/data/new.txt"
			return nil
		},
		FolderCreateFn: func(_ context.Context, args rpcSchema.FolderCreateArgs) error {
			folder = args.Path == "/data" && args.FolderName == "logs"
			return nil
		},
	}
	svc := NewHostService(repo)
	ctx := context.Background()

	if err := svc.FileCreate(ctx, schema.FileCreateArgs{Path: "/data", FileName: "new.txt"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.FileDelete(ctx, schema.FileDeleteArgs{Filepath: "/data/new.txt"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.FolderCreate(ctx, schema.FolderCreateArgs{Path: "/data", FolderName: "logs"}); err != nil {
		t.Fatal(err)
	}
	if !created || !deleted || !folder {
		t.Fatalf("delegation flags = created=%v deleted=%v folder=%v", created, deleted, folder)
	}

	repo.FileDeleteFn = func(context.Context, rpcSchema.FileDeleteArgs) error { return errors.New("boom") }
	if err := svc.FileDelete(ctx, schema.FileDeleteArgs{Filepath: "/data/new.txt"}); err == nil {
		t.Fatal("repository error must propagate")
	}
}
