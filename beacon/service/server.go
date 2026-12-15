// Package service
// Date: 2024/3/6 11:00
// Author: Amu
// Description:
package service

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
)

type options struct {
	ConfigFile string
	ModelFile  ModeConf
}

type Option func(*options)

func SetConfigFile(s string) Option {
	return func(o *options) {
		o.ConfigFile = s
	}
}

func SetModelFile(s string) Option {
	return func(o *options) {
		o.ModelFile = ModeConf(s)
	}
}

// InitHttpServer 启动 HTTP 监听并返回 listenErr 与 shutdown。
// 监听失败不再 panic（避免 goroutine panic 直接 crash 进程、跳过清理），
// 而是通过 listenErr 通知主流程退出；shutdown 使用 ShutdownWithContext
// 让 Fiber.ShutdownTimeout 真正生效。
func InitHttpServer(ctx context.Context, config *Config, app *fiber.App) (<-chan error, func()) {
	appConfig := config.Fiber
	addr := net.JoinHostPort(appConfig.Host, strconv.Itoa(appConfig.Port))
	slog.Info("start http server", "addr", addr)

	listenErr := make(chan error, 1)
	go func() {
		if err := app.Listen(addr); err != nil {
			listenErr <- err
		}
	}()

	shutdown := func() {
		timeout := time.Duration(appConfig.ShutdownTimeout) * time.Second
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		shutdownCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			slog.Warn("app shut down error", "err", err)
		}
	}

	return listenErr, shutdown
}

func Init(ctx context.Context, opts ...Option) (func(), <-chan error, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	injector, cleanFunc, err := BuildInjector(o.ConfigFile, o.ModelFile)
	if err != nil {
		slog.Error("build injector failed", "err", err)
		return nil, nil, err
	}

	// 初始化日志
	// 注：vendored 版 logger（common/logger）底层为 zap，不再桥接到标准库 slog；
	// 业务日志统一走 injector.Logger，slog 包级调用保持默认输出。

	// 安装统计上报不参与启动成败判定。
	go ReportInstallation(ctx, injector.Config)

	// 初始化预设数据。账号、权限或阈值初始化失败时必须阻止服务启动。
	if err := injector.Prepare.Init(injector.App); err != nil {
		cleanFunc()
		return nil, nil, fmt.Errorf("initialize required data: %w", err)
	}

	injector.Edition.start(ctx)

	// 定时任务
	timedTask := injector.Task
	go timedTask.Run()

	// 版本检查（仅当配置启用时）。失败不影响启动。
	var versionChecker *VersionChecker
	if injector.Config.Update.Enable {
		versionChecker = NewVersionChecker(injector.Config)
		SetGlobalVersionChecker(versionChecker)
		go versionChecker.Run()
	}

	listenErr, httpServerCleanFunc := InitHttpServer(ctx, injector.Config, injector.App)

	return func() {
		injector.Edition.stop()
		timedTask.Stop()
		if versionChecker != nil {
			versionChecker.Stop()
		}
		httpServerCleanFunc()
		// gRPC GracefulStop 会等待长连接上的流结束；关停路径必须立即释放
		// 监听与 socket，避免 supervisor 在优雅窗口耗尽后强杀进程。
		if tun := ServerTunnelFromHolder(); tun != nil {
			tun.StopNow()
		}
		cleanFunc()
	}, listenErr, nil
}

func Run(ctx context.Context, opts ...Option) error {
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	cleanFunc, listenErr, err := Init(ctx, opts...)
	if err != nil {
		return err
	}

	for {
		select {
		case sig := <-sc:
			if sig == syscall.SIGHUP {
				// 忽略终端挂起，继续运行。
				continue
			}
			cleanFunc()
			return nil
		case err := <-listenErr:
			cleanFunc()
			return fmt.Errorf("http server listen failed: %w", err)
		}
	}
}
