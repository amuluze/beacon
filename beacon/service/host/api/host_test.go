package api

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"beacon/service/host/service"
	"beacon/service/testutil"
	rpcSchema "common/rpc/schema"

	"github.com/gofiber/fiber/v2"
)

func newHostAPIApp(svc service.IHostService) *fiber.App {
	app := fiber.New()
	api := NewHostAPI(svc)
	app.Get("/host_info", api.HostInfo)
	app.Get("/cpu_trending", api.CPUUsage)
	app.Get("/files", api.FilesSearch)
	app.Post("/file_download", api.FileDownload)
	app.Post("/file_delete", api.FileDelete)
	return app
}

func TestHostAPIReadHandlers(t *testing.T) {
	repo := &testutil.FakeHostRepo{
		HostInfoFn: func(context.Context, rpcSchema.HostInfoArgs) (rpcSchema.HostInfoReply, error) {
			return rpcSchema.HostInfoReply{Hostname: "host-a", OS: "linux"}, nil
		},
		FilesSearchFn: func(context.Context, rpcSchema.FilesSearchArgs) (rpcSchema.FilesSearchReply, error) {
			return rpcSchema.FilesSearchReply{Files: []rpcSchema.FileInfo{{Name: "a.txt", Size: 3}}}, nil
		},
	}
	app := newHostAPIApp(service.NewHostService(repo))

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/host_info", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK || !strings.Contains(string(body), "host-a") {
		t.Fatalf("host_info = %d %s", resp.StatusCode, body)
	}

	resp, err = app.Test(httptest.NewRequest(fiber.MethodGet, "/files?path=%2Fdata", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK || !strings.Contains(string(body), "a.txt") {
		t.Fatalf("files = %d %s", resp.StatusCode, body)
	}
}

func TestHostAPIRejectsInvalidRangeAndMapsServiceErrors(t *testing.T) {
	repo := &testutil.FakeHostRepo{
		CPUUsageFn: func(context.Context, rpcSchema.CPUUsageArgs) (rpcSchema.CPUUsageReply, error) {
			t.Fatal("repository must not be called for invalid range")
			return rpcSchema.CPUUsageReply{}, nil
		},
		FileDownloadFn: func(context.Context, rpcSchema.FileDownloadArgs) (rpcSchema.FileDownloadReply, error) {
			return rpcSchema.FileDownloadReply{}, errors.New("agent offline")
		},
	}
	app := newHostAPIApp(service.NewHostService(repo))

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/cpu_trending?start_time=20&end_time=10", nil))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("invalid range status = %d, want 400", resp.StatusCode)
	}

	req := httptest.NewRequest(fiber.MethodPost, "/file_download", strings.NewReader(`{"filepath":"/data/a"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("service error status = %d, want 500", resp.StatusCode)
	}
}

func TestHostAPIFileDownloadSetsAttachment(t *testing.T) {
	repo := &testutil.FakeHostRepo{
		FileDownloadFn: func(_ context.Context, args rpcSchema.FileDownloadArgs) (rpcSchema.FileDownloadReply, error) {
			if args.SourceFilePath != "/data/a.txt" {
				t.Fatalf("source = %q", args.SourceFilePath)
			}
			return rpcSchema.FileDownloadReply{Filepath: args.SourceFilePath, FileName: "a.txt", Data: []byte("hello")}, nil
		},
	}
	app := newHostAPIApp(service.NewHostService(repo))

	req := httptest.NewRequest(fiber.MethodPost, "/file_download", strings.NewReader(`{"filepath":"/data/a.txt"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusOK || string(body) != "hello" {
		t.Fatalf("download = %d %q", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Content-Disposition"); !strings.Contains(got, "a.txt") {
		t.Fatalf("Content-Disposition = %q", got)
	}
}

func TestHostAPIFileDeleteNoContent(t *testing.T) {
	repo := &testutil.FakeHostRepo{
		FileDeleteFn: func(context.Context, rpcSchema.FileDeleteArgs) error { return nil },
	}
	app := newHostAPIApp(service.NewHostService(repo))
	req := httptest.NewRequest(fiber.MethodPost, "/file_delete", strings.NewReader(`{"filepath":"/data/a.txt"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != fiber.StatusNoContent {
		t.Fatalf("file_delete status = %d, want 204", resp.StatusCode)
	}
}
