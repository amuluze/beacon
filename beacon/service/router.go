// Package service
// Date: 2024/3/6 11:09
// Author: Amu
// Description:
package service

import (
	"time"

	"beacon/pkg/auth"
	"beacon/pkg/authcookie"
	"beacon/pkg/contextx"
	"beacon/service/agent"
	healthapi "beacon/service/health/api"
	"beacon/service/middleware"
	"beacon/service/report"
	systemapi "beacon/service/system/api"
	"beacon/service/terminal"

	"github.com/casbin/casbin/v2"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/google/wire"

	accountAPI "beacon/service/account/api"
	alarmAPI "beacon/service/alarm/api"
	auditAPI "beacon/service/audit/api"
	authAPI "beacon/service/auth/api"
	authService "beacon/service/auth/service"
	containerAPI "beacon/service/container/api"
	dingTalkAPI "beacon/service/dingtalk/api"
	feishuAPI "beacon/service/feishu/api"
	hostAPI "beacon/service/host/api"
	mailAPI "beacon/service/mail/api"
	wecomAPI "beacon/service/wecom/api"
)

var RouterSet = wire.NewSet(wire.Struct(new(Router), "*"), wire.Bind(new(IRouter), new(*Router)))

var _ IRouter = (*Router)(nil)

type IRouter interface {
	Register(app *fiber.App) error
}

type Router struct {
	config         *Config
	auth           auth.Auther
	sessionCookies *authcookie.Manager
	enforcer       *casbin.SyncedEnforcer

	containerAPI *containerAPI.ContainerAPI
	hostAPI      *hostAPI.HostAPI
	authAPI      *authAPI.AuthAPI
	authService  *authService.AuthService
	auditAPI     *auditAPI.AuditAPI
	accountAPI   *accountAPI.AccountAPI
	mailAPI      *mailAPI.MailAPI
	dingTalkAPI  *dingTalkAPI.DingTalkAPI
	feishuAPI    *feishuAPI.FeishuAPI
	wecomAPI     *wecomAPI.WeComAPI
	alarmAPI     *alarmAPI.AlarmAPI
	agentAPI     *agent.API
	systemAPI    *systemapi.SystemAPI
	reportSvc    *report.Service
	edition      editionState

	loggerHandler   *LoggerHandler
	terminalHandler *terminal.Handler

	healthProbe *healthapi.Probe
	certManager *CertManager
}

func (a *Router) RegisterAPI(app *fiber.App) {
	a.authAPI.ReadOnly = a.config.App.ReadOnly
	a.authAPI.NoAuth = a.config.App.NoAuth
	a.registerHealthProbes(app)
	a.registerMiddlewares(app)

	api := app.Group("/api")
	a.registerAPIRoutes(api)
}

// registerHealthProbes sets up health check endpoints (no auth required).
func (a *Router) registerHealthProbes(app *fiber.App) {
	app.Get("/health", a.healthProbe.Liveness)
	app.Get("/ready", a.healthProbe.Readiness)
}

// registerMiddlewares sets up global middlewares: rate limiting, agent ID injection,
// WebSocket upgrade, auth, and casbin.
// commonAuthSkipperPaths lists paths that are exempt from authentication and authorization checks.
// These are typically public endpoints (health probes, login, token refresh) and agent installation.
var commonAuthSkipperPaths = []string{"/health", "/ready", "/api/v1/index/index", "/api/v1/auth/csrf", "/api/v1/auth/login", "/api/v1/auth/token_update", "/api/v1/host/install", "/api/v1/host/report"}

func (a *Router) registerMiddlewares(app *fiber.App) {
	// 会话与权限相关接口不可被浏览器或中间代理缓存；否则登录后可能继续读到
	// 匿名只读的 user_info 旧响应，导致横幅残留。
	app.Use("/api", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderPragma, "no-cache")
		return c.Next()
	})

	app.Use("/api/v1/auth/login", limiter.New(limiter.Config{
		Max:        10,
		Expiration: 60 * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many requests"})
		},
	}))
	app.Use("/api/v1/host/report", limiter.New(limiter.Config{
		Max:        60,
		Expiration: 60 * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			agentID := c.Get("X-Agent-ID")
			if agentID == "" {
				agentID = c.Query("agent_id")
			}
			if agentID != "" {
				return agentID
			}
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many requests"})
		},
	}))

	app.Use(func(c *fiber.Ctx) error {
		agentID := c.Get("X-Agent-ID")
		if agentID == "" {
			agentID = c.Query("agent_id")
		}
		if agentID != "" {
			c.SetUserContext(contextx.NewAgentID(c.UserContext(), agentID))
		}
		return c.Next()
	})
	// 认证模式下的只读守卫先于认证/CSRF 执行，确保写请求稳定得到 403。
	// NoAuth 模式则在可选认证之后执行：匿名会话只读，登录会话恢复正常权限。
	if a.config.App.ReadOnly && !a.config.App.NoAuth {
		app.Use(middleware.ReadOnlyMiddleware(false))
	}

	if a.config.Auth.Enable {
		app.Use("/api", middleware.CSRFMiddleware(a.sessionCookies))
	}

	a.registerWebSocketRoutes(app)

	if a.config.App.NoAuth {
		if a.config.Auth.Enable {
			app.Use(middleware.OptionalUserAuthMiddleware(
				a.auth,
				a.sessionCookies,
				a.authService,
				middleware.AllowPathPrefixSkipper(commonAuthSkipperPaths...),
			))
		}
		// 匿名只读只覆盖监控数据；账户/审计/告警配置/Agent 更新设置与
		// Agent 文件操作必须登录后再由 Casbin 与只读规则裁决。
		app.Use(middleware.AnonymousReadAccessGuard())
		if a.config.Casbin.Enable {
			app.Use(middleware.OptionalCasbinMiddleware(
				a.enforcer,
				middleware.AllowPathPrefixSkipper(commonAuthSkipperPaths...),
			))
		}
		app.Use(middleware.ReadOnlyMiddleware(true))
		return
	}

	if a.config.Auth.Enable {
		app.Use(middleware.UserAuthMiddleware(
			a.auth,
			a.sessionCookies,
			a.authService,
			middleware.AllowPathPrefixSkipper(commonAuthSkipperPaths...),
		))
	}

	if a.config.Casbin.Enable {
		app.Use(middleware.CasbinMiddleware(
			a.enforcer,
			middleware.AllowPathPrefixSkipper(commonAuthSkipperPaths...),
		))
	}
}

func (a *Router) registerWebSocketRoutes(app *fiber.App) {
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	enforcer := a.webSocketEnforcer()

	if a.config.App.NoAuth {
		if a.config.Auth.Enable {
			wsOptional := middleware.OptionalWebSocketUserAuthMiddleware(a.auth, a.sessionCookies, a.authService, enforcer)
			terminalHandler := websocket.New(a.terminalHandler.Handle)
			// 匿名会话只允许读取容器日志；登录后恢复正常终端能力。
			app.Get("/ws/terminal", wsOptional, func(c *fiber.Ctx) error {
				if contextx.FromUserID(c.UserContext()) == "" {
					return fiber.ErrForbidden
				}
				return terminalHandler(c)
			}).Name("终端会话")
			app.Get("/ws/:id", wsOptional, websocket.New(a.loggerHandler.Handler)).Name("读取容器日志")
			return
		}
		app.Get("/ws/terminal", func(c *fiber.Ctx) error {
			return fiber.ErrForbidden
		}).Name("终端会话")
		app.Get("/ws/:id", websocket.New(a.loggerHandler.Handler)).Name("读取容器日志")
		return
	}

	if a.config.Auth.Enable {
		webSocketAuth := middleware.WebSocketUserAuthMiddleware(a.auth, a.sessionCookies, a.authService, enforcer)
		if a.config.App.ReadOnly {
			app.Get("/ws/terminal", func(c *fiber.Ctx) error {
				return fiber.ErrForbidden
			}).Name("终端会话")
		} else {
			app.Get("/ws/terminal", webSocketAuth, websocket.New(a.terminalHandler.Handle)).Name("终端会话")
		}
		app.Get("/ws/:id", webSocketAuth, websocket.New(a.loggerHandler.Handler)).Name("读取容器日志")
		return
	}

	if a.config.App.ReadOnly {
		app.Get("/ws/terminal", func(c *fiber.Ctx) error {
			return fiber.ErrForbidden
		}).Name("终端会话")
	} else {
		app.Get("/ws/terminal", websocket.New(a.terminalHandler.Handle)).Name("终端会话")
	}
	app.Get("/ws/:id", websocket.New(a.loggerHandler.Handler)).Name("读取容器日志")
}

// webSocketEnforcer returns the Casbin enforcer only when authorization is
// enabled, so handshakes are never rejected by policies that are not in force.
func (a *Router) webSocketEnforcer() *casbin.SyncedEnforcer {
	if a.config.Casbin.Enable {
		return a.enforcer
	}
	return nil
}

// registerAPIRoutes registers all v1 API route groups.
func (a *Router) registerAPIRoutes(api fiber.Router) {
	v1 := api.Group("v1")
	a.registerIndexRoutes(v1)
	a.registerAccountRoutes(v1)
	a.registerAgentListRoute(v1)
	a.registerSystemRoutes(v1)
	a.edition.registerRoutes(a, v1)
	a.registerAuthRoutes(v1)
	a.registerContainerRoutes(v1)
	a.registerHostRoutes(v1)
	a.registerAuditRoutes(v1)
	a.registerMailRoutes(v1)
	a.registerDingTalkRoutes(v1)
	a.registerFeishuRoutes(v1)
	a.registerWeComRoutes(v1)
	a.registerAlarmRoutes(v1)
}

func (a *Router) registerIndexRoutes(v1 fiber.Router) {
	g := v1.Group("index")
	g.Get("/index", func(c *fiber.Ctx) error {
		return c.SendString("hello world")
	}).Name("测试")
}

func (a *Router) registerAccountRoutes(v1 fiber.Router) {
	gUser := v1.Group("user")
	gUser.Get("/user_query", a.accountAPI.UserQuery).Name("查询用户")
	gUser.Post("/user_create", a.accountAPI.UserCreate).Name("创建用户")
	gUser.Post("/user_update", a.accountAPI.UserUpdate).Name("更新用户")
	gUser.Post("/user_delete", a.accountAPI.UserDelete).Name("删除用户")

	gRole := v1.Group("role")
	gRole.Get("/role_query", a.accountAPI.RoleQuery).Name("查询角色")
	gRole.Post("/role_create", a.accountAPI.RoleCreate).Name("创建角色")
	gRole.Post("/role_update", a.accountAPI.RoleUpdate).Name("更新角色")
	gRole.Post("/role_delete", a.accountAPI.RoleDelete).Name("删除角色")

	gResource := v1.Group("resource")
	gResource.Get("/resource_query", a.accountAPI.ResourceQuery).Name("查询资源")
	gResource.Post("/resource_status_update", a.accountAPI.ResourceStatusUpdate).Name("更新资源状态")
}

func (a *Router) registerAgentListRoute(v1 fiber.Router) {
	g := v1.Group("agent")
	g.Get("/list", a.agentAPI.List).Name("查询 Agent 列表")
	g.Get("/update_setting", a.agentAPI.UpdateSetting).Name("查询 Agent 自动更新设置")
	g.Post("/update_setting", a.agentAPI.SetUpdateSetting).Name("更新 Agent 自动更新设置")
	g.Post("/upgrade", a.agentAPI.Upgrade).Name("升级 Collia")
}

func (a *Router) registerSystemRoutes(v1 fiber.Router) {
	g := v1.Group("system")
	g.Get("/version", a.systemAPI.Version).Name("查询 Beacon 版本与更新状态")
}

func (a *Router) registerAuthRoutes(v1 fiber.Router) {
	g := v1.Group("auth")
	g.Get("/csrf", a.authAPI.CSRF).Name("获取 CSRF Cookie")
	g.Post("/login", a.authAPI.Login).Name("登录")
	g.Post("/logout", a.authAPI.Logout).Name("登出")
	g.Post("/pass_update", a.authAPI.PassUpdate).Name("更新密码")
	g.Post("/token_update", a.authAPI.TokenUpdate).Name("更新 token")
	g.Get("/user_info", a.authAPI.UserInfo).Name("查询权限")
}

func (a *Router) registerContainerRoutes(v1 fiber.Router) {
	g := v1.Group("container")
	g.Get("/version", a.containerAPI.Version).Name("获取 Docker 版本信息")
	g.Get("/containers", a.containerAPI.ContainerList).Name("获取容器列表")
	g.Get("/summary", a.containerAPI.ContainerSummary).Name("获取容器工作区概览")
	g.Get("/usage", a.containerAPI.Usage).Name("获取容器资源使用情况")
	g.Post("/container_create", a.containerAPI.ContainerCreate).Name("创建容器")
	g.Post("/container_update", a.containerAPI.ContainerUpdate).Name("编辑容器")
	g.Post("/container_start", a.containerAPI.ContainerStart).Name("启动容器")
	g.Post("/container_stop", a.containerAPI.ContainerStop).Name("停止容器")
	g.Post("/container_restart", a.containerAPI.ContainerRestart).Name("重启容器")
	g.Post("/container_remove", a.containerAPI.ContainerRemove).Name("删除容器")
	g.Get("/images", a.containerAPI.ImageList).Name("获取镜像列表")
	g.Post("/image_remove", a.containerAPI.ImageRemove).Name("删除镜像")
	g.Post("/images_prune", a.containerAPI.ImagesPrune).Name("清理虚悬镜像")
	g.Post("/image_pull", a.containerAPI.ImagePull).Name("拉取镜像")
	g.Post("/image_import", a.containerAPI.ImageImport).Name("导入镜像")
	g.Post("/network_create", a.containerAPI.NetworkCreate).Name("创建网络")
	g.Post("/network_delete", a.containerAPI.NetworkDelete).Name("删除网络")
	g.Get("/networks", a.containerAPI.NetworkList).Name("获取网络列表")
	g.Get("/get_docker_registry_mirrors", a.containerAPI.GetDockerRegistryMirrors).Name("获取 Docker 镜像设置")
	g.Post("/set_docker_registry_mirrors", a.containerAPI.SetDockerRegistryMirrors).Name("更新 Docker 镜像设置")
}

func (a *Router) registerHostRoutes(v1 fiber.Router) {
	g := v1.Group("host")
	g.Get("/install", a.AgentInstallScript).Name("获取 Collia 安装脚本")
	g.Get("/install/ca", a.AgentInstallCA).Name("下载 Collia 控制 CA")
	g.Get("/install/package", a.AgentInstallPackage).Name("下载 Collia 安装包")
	g.Get("/install/config", a.AgentInstallConfig).Name("下载 Collia 配置")
	g.Get("/install/certs", a.AgentInstallCerts).Name("下载 Collia 证书")
	g.Post("/get_install_token", a.AgentInstallToken).Name("获取 Collia 安装令牌")
	g.Post("/report", a.reportSvc.HandleReport).Name("Agent 上报监控数据")
	g.Get("/host_info", a.hostAPI.HostInfo).Name("获取主机信息")
	g.Get("/cpu_info", a.hostAPI.CPUInfo).Name("获取 CPU 信息")
	g.Get("/mem_info", a.hostAPI.MemInfo).Name("获取内存信息")
	g.Get("/disk_info", a.hostAPI.DiskInfo).Name("获取磁盘信息")
	g.Get("/cpu_trending", a.hostAPI.CPUUsage).Name("获取 CPU 使用率")
	g.Get("/mem_trending", a.hostAPI.MemUsage).Name("获取内存使用率")
	g.Get("/disk_trending", a.hostAPI.DiskUsage).Name("获取磁盘使用率")
	g.Get("/net_trending", a.hostAPI.NetUsage).Name("获取网络使用率")
	g.Get("/net_conn_trending", a.hostAPI.NetConnUsage).Name("获取网络连接数")
	g.Get("/file_search", a.hostAPI.FilesSearch).Name("文件搜索")
	g.Post("/file_download", a.hostAPI.FileDownload).Name("文件下载")
	g.Post("/file_delete", a.hostAPI.FileDelete).Name("删除文件")
	g.Post("/file_create", a.hostAPI.FileCreate).Name("创建文件")
	g.Post("/folder_create", a.hostAPI.FolderCreate).Name("创建文件夹")
}

func (a *Router) registerAuditRoutes(v1 fiber.Router) {
	g := v1.Group("audit")
	g.Get("/query", a.auditAPI.AuditQuery).Name("获取审计日志")
}

func (a *Router) registerMailRoutes(v1 fiber.Router) {
	g := v1.Group("mail")
	g.Post("/mail_create", a.mailAPI.MailCreate).Name("创建邮件告警配置")
	g.Post("/mail_update", a.mailAPI.MailUpdate).Name("更新邮件告警配置")
	g.Get("/mail_query", a.mailAPI.MailQuery).Name("查询邮件告警配置")
	g.Post("/mail_test", a.mailAPI.MailTest).Name("测试邮件告警")
}

func (a *Router) registerDingTalkRoutes(v1 fiber.Router) {
	g := v1.Group("dingtalk")
	g.Get("/query", a.dingTalkAPI.Query).Name("查询钉钉告警配置")
	g.Post("/update", a.dingTalkAPI.Update).Name("更新钉钉告警配置")
	g.Post("/test", a.dingTalkAPI.Test).Name("测试钉钉告警")
}

func (a *Router) registerFeishuRoutes(v1 fiber.Router) {
	g := v1.Group("feishu")
	g.Get("/query", a.feishuAPI.Query).Name("查询飞书告警配置")
	g.Post("/update", a.feishuAPI.Update).Name("更新飞书告警配置")
	g.Post("/test", a.feishuAPI.Test).Name("测试飞书告警")
}

func (a *Router) registerWeComRoutes(v1 fiber.Router) {
	g := v1.Group("wecom")
	g.Get("/query", a.wecomAPI.Query).Name("查询企业微信告警配置")
	g.Post("/update", a.wecomAPI.Update).Name("更新企业微信告警配置")
	g.Post("/test", a.wecomAPI.Test).Name("测试企业微信告警")
}

func (a *Router) registerAlarmRoutes(v1 fiber.Router) {
	g := v1.Group("alarm")
	g.Post("/alarm_update", a.alarmAPI.AlarmUpdate).Name("更新告警阈值")
	g.Get("/alarm_query", a.alarmAPI.AlarmQuery).Name("查询告警阈值")
	g.Get("/message_setting", a.alarmAPI.AlarmMessageSettingQuery).Name("查询告警消息标题")
	g.Post("/message_setting_update", a.alarmAPI.AlarmMessageSettingUpdate).Name("更新告警消息标题")
}

func (a *Router) Register(app *fiber.App) error {
	a.RegisterAPI(app)
	return nil
}
