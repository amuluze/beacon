// Package service
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"beacon/service/agent"
	"beacon/service/report"

	rpcSchema "common/rpc/schema"
	tunnelpkg "common/rpc/tunnel"

	"github.com/amuluze/amutool/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/wire"
)

var InjectorSet = wire.NewSet(NewInjector)

type Injector struct {
	App           *fiber.App
	Router        *Router
	Config        *Config
	Prepare       *Prepare
	Task          *TimedTask
	ReportService *report.Service
	Edition       editionState
	Logger        *logger.Logger
}

func NewInjector(app *fiber.App, router *Router, prepare *Prepare, config *Config, task *TimedTask, reportService *report.Service, agentService *agent.Service, edition editionState, logx *logger.Logger) (*Injector, error) {
	// 上报端点接受静态安装令牌或按 Agent 派生的节点令牌；安装配置不再
	// 下发全局静态令牌。新旧 Agent 在同一端点并存。
	reportService.SetTokenValidator(func(agentID, token string) bool {
		return validAgentToken(config.AgentInstall.Token, agentTokenPurposeReport, agentID, token)
	})
	if agentService != nil {
		reportService.SetAdmission(agentService.AdmitReport)
	}

	// Monitoring batches are pushed over the control-connection data stream
	// (same connection as the control channel, separate stream). The HTTP
	// report endpoint stays available as a compatibility fallback.
	if tun := ServerTunnelFromHolder(); tun != nil {
		tun.SetDataHandler(newTunnelReportHandler(reportService))
		// 数据处理器就位后才开始接受 Agent 连接，消除启动窗口的静默丢批。
		go func() {
			if err := tun.Start(controlListenAddress(config)); err != nil {
				slog.Error("reverse tunnel server stopped", "err", err)
			}
		}()
	}
	return &Injector{
		App:           app,
		Router:        router,
		Config:        config,
		Prepare:       prepare,
		Task:          task,
		ReportService: reportService,
		Edition:       edition,
		Logger:        logx,
	}, nil
}

// newTunnelReportHandler builds the data-stream handler that stores monitoring
// batches. It reuses the HTTP report service store path, so the batch atomicity
// contract stays identical on both channels.
func newTunnelReportHandler(svc *report.Service) tunnelpkg.DataHandler {
	return func(_ context.Context, agentID string, method string, payload []byte) error {
		if svc == nil {
			return errors.New("report service unavailable")
		}
		if method != rpcSchema.ReportMethod {
			return fmt.Errorf("unsupported tunnel method %q", method)
		}
		var args rpcSchema.MonitorReportArgs
		if err := json.Unmarshal(payload, &args); err != nil {
			return fmt.Errorf("decode report args: %w", err)
		}
		// The stream identity comes from the authenticated registration; the
		// payload must not claim a different agent.
		if args.AgentID != agentID {
			return fmt.Errorf("agent id mismatch: stream=%q payload=%q", agentID, args.AgentID)
		}
		return svc.Store(args)
	}
}
