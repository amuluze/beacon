// Package service
package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"collia/service/report"
	"collia/service/task"
	rpcSchema "common/rpc/schema"
	transporttls "common/transport/tlsconfig"

	"github.com/amuluze/amutool/timex"
	"github.com/amuluze/docker"
)

type TimedTask struct {
	agentID string
	task    task.ITask
	ticker  timex.Ticker
	stopCh  chan struct{}
	// execGate 将在途采集限制为单槽：上一轮未完成时新 tick 直接丢弃。
	execGate     chan struct{}
	reportClient *report.Client
	dataPusher   DataPusher
}

// DataPusher pushes a monitoring batch over the tunnel data stream.
// The tunnel data stream is the primary report channel; the HTTP client is
// the compatibility fallback used while the stream is unavailable.
type DataPusher interface {
	// DataReady reports whether the data stream can accept payloads.
	DataReady() bool
	// PushData sends one payload to the Server over the data stream.
	PushData(method string, payload []byte) error
}

// SetDataPusher wires the tunnel data stream as the primary report channel.
func (a *TimedTask) SetDataPusher(pusher DataPusher) {
	a.dataPusher = pusher
}

func NewTimedTask(conf *Config) *TimedTask {
	interval := conf.Task.Interval
	tk := timex.NewTicker(time.Duration(interval) * time.Second)
	manager, err := docker.NewManager()
	if err != nil {
		slog.Error("create docker manager failed", "error", err)
		return nil
	}

	dev := make(map[string]struct{})
	for _, d := range conf.Task.Disk.Devices {
		dev[d] = struct{}{}
	}

	eth := make(map[string]struct{})
	for _, d := range conf.Task.Ethernet.Names {
		eth[d] = struct{}{}
	}

	newTask := task.NewTask(interval, manager, dev, eth)

	var rptClient *report.Client
	if conf.Task.Report.URL != "" {
		rptClient = report.NewClient(conf.Task.Report.URL, conf.Task.Report.Token, buildReportTLSConfig(conf))
	}

	return &TimedTask{
		agentID:      conf.Task.Report.AgentID,
		task:         newTask,
		ticker:       tk,
		stopCh:       make(chan struct{}),
		execGate:     make(chan struct{}, 1),
		reportClient: rptClient,
	}
}

// buildReportTLSConfig builds the TLS config for the HTTPS report client.
// The report endpoint is the Server's public HTTPS API (authenticated by
// X-Install-Token), so the certificate must be verified against the report
// URL's host name and the system trust store — the control plane's mTLS
// server_name identifies the tunnel server certificate ("beacon/collia") and
// must not be reused here. The control-plane CA is still added so self-signed
// deployments keep working.
func buildReportTLSConfig(conf *Config) *tls.Config {
	if !conf.Control.TLS.Enable {
		return nil
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if caPEM, err := os.ReadFile(filepath.Join(conf.Control.TLS.CertDir, transporttls.CACertFile)); err == nil {
		pool.AppendCertsFromPEM(caPEM)
	} else {
		slog.Warn("read control plane ca for report client failed", "error", err)
	}
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    pool,
	}
	// 客户端证书仅在存在时附带：部分部署要求上报也走 mTLS。
	certPath := filepath.Join(conf.Control.TLS.CertDir, transporttls.TLSCertFile)
	keyPath := filepath.Join(conf.Control.TLS.CertDir, transporttls.TLSKeyFile)
	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg
}

func (a *TimedTask) Execute() {
	r, err := a.task.Report(time.Now())
	if err != nil {
		slog.Error("report collection failed", "error", err)
		return
	}
	if (a.reportClient != nil || a.dataPusher != nil) && r != nil {
		// Use the batch completion time so the timestamp reflects when all
		// collected values became ready for transport, rather than when a
		// potentially long Docker/host collection cycle started.
		args := a.buildReportArgs(time.Now(), r)
		a.pushReport(args)
	}
}

// pushReport sends one monitoring batch. The tunnel data stream (same
// connection as the control channel) is the primary channel; the deprecated
// HTTP endpoint is the fallback while the stream is unavailable. Failures are
// logged and dropped: batches are not queued locally, the next collection
// cycle produces a fresh sample.
func (a *TimedTask) pushReport(args rpcSchema.MonitorReportArgs) {
	if a.dataPusher != nil && a.dataPusher.DataReady() {
		payload, err := json.Marshal(args)
		if err != nil {
			slog.Error("marshal report failed", "error", err)
		} else if err := a.dataPusher.PushData(rpcSchema.ReportMethod, payload); err != nil {
			slog.Warn("tunnel report push failed, falling back to http", "agent", args.AgentID, "error", err)
		} else {
			slog.Info("report pushed over tunnel", "agent", args.AgentID,
				"cpu", args.CPU.CPUPercent,
				"mem", args.Memory.MemPercent,
				"disks", len(args.Disks),
				"containers", len(args.Containers),
			)
			return
		}
	}
	if a.reportClient == nil {
		return
	}
	if err := a.reportClient.Push(context.Background(), args); err != nil {
		slog.Error("push report failed", "error", err)
	}
}

func (a *TimedTask) buildReportArgs(ts time.Time, r *task.MonitorReport) rpcSchema.MonitorReportArgs {
	args := rpcSchema.MonitorReportArgs{
		AgentID: a.agentID,
	}

	// Host
	if r.Host != nil {
		args.Host = rpcSchema.HostReport{
			Timestamp:       ts,
			Uptime:          r.Host.Uptime,
			Hostname:        r.Host.Hostname,
			Os:              r.Host.Os,
			Platform:        r.Host.Platform,
			PlatformVersion: r.Host.PlatformVersion,
			KernelArch:      r.Host.KernelArch,
			KernelVersion:   r.Host.KernelVersion,
		}
	}

	// CPU
	if r.CPU != nil {
		args.CPU = rpcSchema.CPUReport{Timestamp: ts, CPUPercent: r.CPU.CPUPercent, CPUCount: r.CPU.CPUCount}
	}

	// Memory
	if r.Memory != nil {
		args.Memory = rpcSchema.MemoryReport{
			Timestamp:  ts,
			MemPercent: r.Memory.MemPercent,
			MemTotal:   r.Memory.MemTotal,
			MemUsed:    r.Memory.MemUsed,
		}
	}

	// Disk
	for _, d := range r.Disks {
		args.Disks = append(args.Disks, rpcSchema.DiskReport{
			Timestamp:   ts,
			Device:      d.Device,
			DiskPercent: d.DiskPercent,
			DiskTotal:   d.DiskTotal,
			DiskUsed:    d.DiskUsed,
			DiskRead:    d.DiskRead,
			DiskWrite:   d.DiskWrite,
		})
	}

	// Net
	for _, n := range r.Nets {
		args.Nets = append(args.Nets, rpcSchema.NetReport{
			Timestamp: ts,
			Ethernet:  n.Ethernet,
			NetRecv:   n.NetRecv,
			NetSend:   n.NetSend,
		})
	}

	// NetConn：连接数按主机统计，与 Nets 的网卡维度互不影响。
	if r.NetConn != nil {
		args.NetConn = rpcSchema.NetConnReport{
			Timestamp:   ts,
			Total:       r.NetConn.Total,
			Established: r.NetConn.Established,
			TimeWait:    r.NetConn.TimeWait,
			Listen:      r.NetConn.Listen,
			CloseWait:   r.NetConn.CloseWait,
		}
	}

	// Docker
	if r.Docker != nil {
		args.Docker = rpcSchema.DockerReport{
			Timestamp:     ts,
			DockerVersion: r.Docker.DockerVersion,
			APIVersion:    r.Docker.APIVersion,
			MinAPIVersion: r.Docker.MinAPIVersion,
			GitCommit:     r.Docker.GitCommit,
			GoVersion:     r.Docker.GoVersion,
			Os:            r.Docker.Os,
			Arch:          r.Docker.Arch,
		}
	}

	// Containers
	for _, c := range r.Containers {
		args.Containers = append(args.Containers, rpcSchema.ContainerReport{
			Timestamp:   ts,
			ContainerID: c.ContainerID,
			Name:        c.Name,
			Image:       c.Image,
			Network:     c.Network,
			IP:          c.IP,
			Ports:       c.Ports,
			State:       c.State,
			Uptime:      c.Uptime,
			CPUPercent:  c.CPUPercent,
			MemPercent:  c.MemPercent,
			MemUsage:    c.MemUsage,
			MemLimit:    c.MemLimit,
			Labels:      c.Labels,
		})
	}

	// Images
	for _, im := range r.Images {
		args.Images = append(args.Images, rpcSchema.ImageReport{
			Timestamp: ts,
			ImageID:   im.ImageID,
			Name:      im.Name,
			Tag:       im.Tag,
			Created:   im.Created,
			Size:      im.Size,
			Number:    im.Number,
		})
	}

	// Networks
	for _, n := range r.Networks {
		args.Networks = append(args.Networks, rpcSchema.NetworkReport{
			Timestamp: ts,
			NetworkID: n.NetworkID,
			Name:      n.Name,
			Driver:    n.Driver,
			Scope:     n.Scope,
			Created:   n.Created,
			Internal:  n.Internal,
			Subnet:    n.Subnet,
			Gateway:   n.Gateway,
			Labels:    n.Labels,
		})
	}

	return args
}

// tryExecute 非阻塞地启动一轮采集：上一轮仍在途时丢弃本 tick，
// 避免慢采集（3s CPU 采样 + 逐容器 stats）叠加放大 goroutine 与 Docker API 压力。
func (a *TimedTask) tryExecute() {
	select {
	case a.execGate <- struct{}{}:
		go func() {
			defer func() { <-a.execGate }()
			a.Execute()
		}()
	default:
		slog.Warn("previous collection still in flight, skipping tick")
	}
}

func (a *TimedTask) Run() {
	for {
		select {
		case <-a.ticker.Chan():
			a.tryExecute()
		case <-a.stopCh:
			fmt.Println("task exit")
			return
		}
	}
}

func (a *TimedTask) Stop() {
	close(a.stopCh)
	if a.reportClient != nil {
		if err := a.reportClient.Close(); err != nil {
			slog.Error("close report client failed", "error", err)
		}
	}
}
