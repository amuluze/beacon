// Package api
// Date: 2024/3/6 12:53
// Author: Amu
// Description:
package api

import (
	"beacon/pkg/fiberx"
	"beacon/pkg/validatex"
	"beacon/service/host/service"
	"beacon/service/schema"

	"beacon/pkg/errors"

	"github.com/gofiber/fiber/v2"
)

type HostAPI struct {
	HostService service.IHostService
}

func NewHostAPI(hostService service.IHostService) *HostAPI {
	return &HostAPI{HostService: hostService}
}

func (a *HostAPI) HostInfo(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	uptime, err := a.HostService.HostInfo(c)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, uptime)
}

func (a *HostAPI) CPUInfo(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	cpuInfo, err := a.HostService.CPUInfo(c)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, cpuInfo)
}

func (a *HostAPI) CPUUsage(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.CPUUsageArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	usage, err := a.HostService.CPUUsage(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, usage)
}

func (a *HostAPI) MemInfo(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	memInfo, err := a.HostService.MemInfo(c)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, memInfo)
}

func (a *HostAPI) MemUsage(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.MemoryUsageArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	usage, err := a.HostService.MemUsage(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, usage)
}

func (a *HostAPI) DiskInfo(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	diskInfo, err := a.HostService.DiskInfo(c)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, diskInfo)
}

func (a *HostAPI) DiskUsage(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.DiskUsageArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	usage, err := a.HostService.DiskUsage(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, usage)
}

func (a *HostAPI) NetUsage(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.NetworkUsageArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	usage, err := a.HostService.NetUsage(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, usage)
}

func (a *HostAPI) NetConnUsage(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.NetConnUsageArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	usage, err := a.HostService.NetConnUsage(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, usage)
}

func (a *HostAPI) FilesSearch(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.FilesSearchArgs
	if err := fiberx.ParseQuery(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	files, err := a.HostService.FilesSearch(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.Success(ctx, files)
}

func (a *HostAPI) FileDownload(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.FileDownloadArgs
	if err := fiberx.ParseBody(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}

	res, err := a.HostService.FileDownload(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	ctx.Attachment(res.FileName)
	return ctx.Send(res.Data)
}
func (a *HostAPI) FileDelete(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.FileDeleteArgs
	if err := fiberx.ParseBody(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	err := a.HostService.FileDelete(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.NoContent(ctx)
}

func (a *HostAPI) FileCreate(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.FileCreateArgs
	if err := fiberx.ParseBody(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	err := a.HostService.FileCreate(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.NoContent(ctx)
}

func (a *HostAPI) FolderCreate(ctx *fiber.Ctx) error {
	c := ctx.UserContext()
	var args schema.FolderCreateArgs
	if err := fiberx.ParseBody(ctx, &args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	if err := validatex.ValidateStruct(&args); err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	err := a.HostService.FolderCreate(c, args)
	if err != nil {
		return fiberx.Failure(ctx, errors.FromError(err))
	}
	return fiberx.NoContent(ctx)
}
