// Package middleware
// Date: 2024/3/27 16:20
// Author: Amu
// Description:
package middleware

import (
	"context"
	"log/slog"
	"net/url"
	"strings"

	"beacon/pkg/auth"
	"beacon/pkg/authcookie"
	"beacon/pkg/contextx"
	"beacon/pkg/errors"
	"beacon/pkg/fiberx"
	"beacon/service/schema"

	"github.com/casbin/casbin/v2"
	"github.com/gofiber/fiber/v2"
)

type PasswordChangeChecker interface {
	MustChangePassword(ctx context.Context, userID string) (bool, error)
}

var passwordChangeAllowedPaths = map[string]struct{}{
	"/api/v1/auth/logout":      {},
	"/api/v1/auth/pass_update": {},
	"/api/v1/auth/user_info":   {},
}

func wrapUserAuthContext(c *fiber.Ctx, userID string, username string) {
	ctx := contextx.NewUserID(c.UserContext(), userID)
	ctx = contextx.NewUsername(ctx, username)
	c.SetUserContext(ctx)
}

// CSRFMiddleware applies double-submit CSRF protection to browser sessions.
// Public machine-to-machine endpoints remain unaffected because they do not
// carry Beacon session cookies. Login always requires the pre-authentication
// CSRF cookie/header pair to prevent login-CSRF session swapping.
func CSRFMiddleware(manager *authcookie.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if err := manager.EnsureCSRFToken(c); err != nil {
			slog.Error("create csrf token failed", "error", err)
			return fiberx.Failure(c, errors.Error{Status: fiber.StatusInternalServerError, Msg: errors.InternalServerError})
		}
		if isSafeMethod(c.Method()) {
			return c.Next()
		}
		if c.Path() != "/api/v1/auth/login" && manager.AccessToken(c) == "" && manager.RefreshToken(c) == "" {
			return c.Next()
		}
		if err := manager.ValidateCSRF(c); err != nil {
			slog.Warn("csrf token rejected", "path", c.Path())
			return fiberx.Forbidden(c)
		}
		return c.Next()
	}
}

func isSafeMethod(method string) bool {
	switch method {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return true
	default:
		return false
	}
}

// WebSocketUserAuthMiddleware authenticates a same-origin WebSocket handshake
// with the HttpOnly access-token cookie before the connection is upgraded.
// Identity is stored in both UserContext and Fiber locals because websocket.Conn
// carries locals across the upgrade. After identity resolution the handshake is
// rejected for mandated password changes and, when an enforcer is supplied, for
// sessions that Casbin does not allow to open this GET path.
func WebSocketUserAuthMiddleware(a auth.Auther, manager *authcookie.Manager, checker PasswordChangeChecker, enforcer *casbin.SyncedEnforcer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !sameWebSocketOrigin(c) {
			slog.Warn("cross-origin websocket rejected")
			return fiberx.Unauthorized(c)
		}
		userID, username, err := a.ParseToken(manager.AccessToken(c), "access_token")
		if err != nil {
			slog.Warn("websocket session rejected")
			return fiberx.Unauthorized(c)
		}

		wrapUserAuthContext(c, userID, username)
		c.Locals("user_id", userID)
		c.Locals("username", username)
		if !checkMustChangePassword(c, checker, userID) {
			return nil
		}
		return enforceWebSocketCasbin(c, enforcer, userID)
	}
}

// OptionalWebSocketUserAuthMiddleware accepts anonymous and authenticated
// same-origin WebSocket handshakes. The terminal route must still reject an
// empty user context; container logs remain available to anonymous visitors.
// Anonymous handshakes skip the password-change and Casbin checks entirely.
func OptionalWebSocketUserAuthMiddleware(a auth.Auther, manager *authcookie.Manager, checker PasswordChangeChecker, enforcer *casbin.SyncedEnforcer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !sameWebSocketOrigin(c) {
			slog.Warn("cross-origin websocket rejected")
			return fiberx.Unauthorized(c)
		}
		if manager.AccessToken(c) == "" {
			return c.Next()
		}
		userID, username, err := a.ParseToken(manager.AccessToken(c), "access_token")
		if err != nil {
			slog.Warn("optional websocket session rejected")
			return fiberx.Unauthorized(c)
		}
		wrapUserAuthContext(c, userID, username)
		c.Locals("user_id", userID)
		c.Locals("username", username)
		if !checkMustChangePassword(c, checker, userID) {
			return nil
		}
		return enforceWebSocketCasbin(c, enforcer, userID)
	}
}

// checkMustChangePassword fails closed when the password-change state cannot be
// read and rejects sessions that still owe a password change. It writes the
// rejection response and reports whether the request may continue.
func checkMustChangePassword(c *fiber.Ctx, checker PasswordChangeChecker, userID string) bool {
	if checker == nil {
		return true
	}
	mustChange, err := checker.MustChangePassword(c.UserContext(), userID)
	if err != nil {
		slog.Error("password change state lookup failed", "error", err)
		_ = fiberx.Failure(c, errors.Error{Status: fiber.StatusInternalServerError, Msg: errors.InternalServerError})
		return false
	}
	if _, allowed := passwordChangeAllowedPaths[c.Path()]; mustChange && !allowed {
		_ = fiberx.Failure(c, errors.Error{Status: fiber.StatusForbidden, Msg: "password change required"})
		return false
	}
	return true
}

// enforceWebSocketCasbin authorizes the handshake as a GET against the route
// resource path (e.g. /ws/:id), which is what InitAccount stores as
// model.Resource.Path. Using the concrete request path would make dynamic log
// routes miss their policy and reject every logged-in user.
func enforceWebSocketCasbin(c *fiber.Ctx, enforcer *casbin.SyncedEnforcer, userID string) error {
	if enforcer == nil || userID == "" {
		return c.Next()
	}
	allowed, err := enforcer.Enforce(userID, c.Route().Path, fiber.MethodGet)
	if err != nil {
		slog.Error("websocket casbin enforcement failed", "error", err)
		return fiberx.Failure(c, errors.Error{Status: fiber.StatusInternalServerError, Msg: errors.InternalServerError})
	}
	if !allowed {
		return fiberx.Forbidden(c)
	}
	return c.Next()
}

func sameWebSocketOrigin(c *fiber.Ctx) bool {
	origin, err := url.Parse(c.Get(fiber.HeaderOrigin))
	if err != nil || origin.Scheme == "" || origin.Host == "" {
		return false
	}
	wantScheme := "http"
	if fiberx.IsHTTPS(c) {
		wantScheme = "https"
	}
	return strings.EqualFold(origin.Scheme, wantScheme) && strings.EqualFold(origin.Host, string(c.Context().Host()))
}

func UserAuthMiddleware(a auth.Auther, manager *authcookie.Manager, checker PasswordChangeChecker, skippers ...SkipperFunc) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if SkipHandler(c, skippers...) {
			var args schema.LoginArgs
			_ = fiberx.ParseBody(c, &args)
			if c.Path() == "/api/v1/auth/login" {
				if err := a.RecordAudit(c.UserContext(), args.Username, "登录", ""); err != nil {
					slog.Error("login audit failed", "error", err)
				}
			}
			return c.Next()
		}

		var userID string
		var username string
		var err error
		userID, username, err = a.ParseToken(manager.AccessToken(c), "access_token")

		if errors.Is(err, auth.ErrInvalidToken) {
			slog.Error("invalid token", "err", err)
			return fiberx.Unauthorized(c)
		} else if err != nil {
			slog.Error("token parse failed", "error", err)
			return fiberx.Unauthorized(c)
		}

		wrapUserAuthContext(c, userID, username)
		if !checkMustChangePassword(c, checker, userID) {
			return nil
		}

		err = c.Next()
		if err == nil {
			// 只记录成功的具名 POST：被权限拒绝的请求仍会以 nil error 返回，
			// 但它们没有可读的操作名，写入会产生空 operate/object 审计行。
			operate := c.Route().Name
			if c.Method() == "POST" && operate != "" && c.Response().StatusCode() < fiber.StatusBadRequest {
				if auditErr := a.RecordAudit(c.UserContext(), username, operate, contextx.AuditObject(c.UserContext())); auditErr != nil {
					slog.Error("record audit failed", "error", auditErr)
				}
			}
			return nil
		}
		return err
	}
}

// OptionalUserAuthMiddleware authenticates a session when one is present but
// permits anonymous access otherwise. It is used by public read-only
// deployments so visitors can browse anonymously and still log in explicitly.
// A partial session (refresh cookie without an access token) is rejected as
// unauthorized so the frontend can rotate it instead of silently downgrading.
func OptionalUserAuthMiddleware(a auth.Auther, manager *authcookie.Manager, checker PasswordChangeChecker, skippers ...SkipperFunc) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if SkipHandler(c, skippers...) {
			if c.Path() == "/api/v1/auth/login" {
				var args schema.LoginArgs
				_ = fiberx.ParseBody(c, &args)
				if err := a.RecordAudit(c.UserContext(), args.Username, "登录", ""); err != nil {
					slog.Error("login audit failed", "error", err)
				}
			}
			return c.Next()
		}

		accessToken := manager.AccessToken(c)
		if accessToken == "" {
			if manager.RefreshToken(c) != "" {
				return fiberx.Unauthorized(c)
			}
			return c.Next()
		}

		userID, username, err := a.ParseToken(accessToken, "access_token")
		if err != nil {
			slog.Error("optional token parse failed", "err", err)
			return fiberx.Unauthorized(c)
		}

		wrapUserAuthContext(c, userID, username)
		if !checkMustChangePassword(c, checker, userID) {
			return nil
		}

		err = c.Next()
		if err == nil {
			operate := c.Route().Name
			if c.Method() == "POST" && operate != "" && c.Response().StatusCode() < fiber.StatusBadRequest {
				if auditErr := a.RecordAudit(c.UserContext(), username, operate, contextx.AuditObject(c.UserContext())); auditErr != nil {
					slog.Error("record audit failed", "error", auditErr)
				}
			}
			return nil
		}
		return err
	}
}
