package service

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// TestInitHttpServerReportsListenFailure 验证端口占用不再在 goroutine 内
// panic 崩溃进程，而是把错误交给主流程做清理与可见失败。
func TestInitHttpServerReportsListenFailure(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen occupied port: %v", err)
	}
	defer func() { _ = occupied.Close() }()
	port := occupied.Addr().(*net.TCPAddr).Port

	app := fiber.New()
	listenErr, shutdown := InitHttpServer(context.Background(), &Config{
		Fiber: Fiber{Host: "127.0.0.1", Port: port, ShutdownTimeout: 1},
	}, app)
	defer shutdown()

	select {
	case err := <-listenErr:
		if err == nil {
			t.Fatal("listen error channel received nil")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listen failure was not reported")
	}
}
