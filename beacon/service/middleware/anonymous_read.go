package middleware

import (
	"strings"

	"beacon/pkg/contextx"
	"beacon/pkg/fiberx"

	"github.com/gofiber/fiber/v2"
)

// anonymousDeniedPrefixes 是 NoAuth 匿名会话不得访问的敏感读接口。
// 匿名只读只覆盖监控数据；账户、审计、告警/通知配置、Agent 更新设置与
// 主机文件操作必须登录后再由 Casbin 与只读中间件裁决。
var anonymousDeniedPrefixes = []string{
	"/api/v1/user/",
	"/api/v1/role/",
	"/api/v1/resource/",
	"/api/v1/audit/",
	"/api/v1/mail/",
	"/api/v1/dingtalk/",
	"/api/v1/feishu/",
	"/api/v1/wecom/",
	"/api/v1/alarm/",
	"/api/v1/agent/update_setting",
	"/api/v1/host/file_search",
	"/api/v1/host/file_download",
}

// AnonymousReadAccessGuard 拒绝匿名会话访问敏感读接口；登录会话继续
// 由 Casbin 与只读中间件决定权限。仅用于 NoAuth 分支。
func AnonymousReadAccessGuard() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if contextx.FromUserID(c.UserContext()) != "" {
			return c.Next()
		}
		path := c.Path()
		// 写请求仍由 ReadOnlyMiddleware 统一返回 403 read-only mode；
		// 仅 file_download 是只读白名单中的 POST，需要在这里先拒绝匿名。
		if !isSafeMethod(c.Method()) {
			if path == "/api/v1/host/file_download" {
				return fiberx.Unauthorized(c)
			}
			return c.Next()
		}
		for _, prefix := range anonymousDeniedPrefixes {
			if strings.HasPrefix(path, prefix) {
				return fiberx.Unauthorized(c)
			}
		}
		return c.Next()
	}
}
