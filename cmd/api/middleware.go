package main

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) withRecover() echo.MiddlewareFunc {
	return middleware.RecoverWithConfig(middleware.RecoverConfig{})
}

func (app *application) withRequestLogger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogRemoteIP:     true,
		LogStatus:       true,
		LogMethod:       true,
		LogURI:          true,
		LogLatency:      true,
		LogResponseSize: true,
		HandleError:     true,
		LogValuesFunc: func(ctx *echo.Context, v middleware.RequestLoggerValues) error {

			var message string
			switch {
			case v.Status >= 300 && v.Status <= 399:
				message = "Redirect"
			case v.Status >= 400 && v.Status <= 499:
				message = "Client Error"
			case v.Status >= 500:
				message = "Server Error"
			default:
				message = "Success"
			}

			app.logger.Info(message,
				"code", v.Status,
				"method", v.Method,
				"url", v.URI,
				"ip_addr", v.RemoteIP,
				"response_time", v.Latency,
				"response_size", v.ResponseSize,
			)

			return nil
		},
	})
}

func (app *application) withCORS() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: app.config.Cors.TrustedOrigins,
	})
}

func (app *application) withCheckAuthenticationByCookie(cookieName string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			ctx.Response().Header().Add("Vary", "Cookie")

			cookie, err := ctx.Cookie(cookieName)
			if err != nil || cookie.Value == "" {
				app.contextSetSession(ctx, data.AnonymousUser, nil, SessionScopeAnonymus)
				return next(ctx)
			}

			authToken, err := app.models.Tokens.GetOneByValue(data.ScopeAuthentication, cookie.Value)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrInvalidAuthenticationToken()
				default:
					return app.ErrInternalServer(err, "[withAuthentication] failed to get token by value", ctx.Request())
				}
			}

			user, err := app.models.Users.GetOneForToken(data.ScopeAuthentication, authToken.ValuePlain)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrInvalidAuthenticationToken()
				default:
					return app.ErrInternalServer(err, "[withAuthentication] failed to get user for token", ctx.Request())
				}
			}

			user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
			if err != nil {
				return app.ErrInternalServer(err, "[withAuthentication] failed to get roles for user", ctx.Request())
			}

			var sessionScope SessionScope

			isFrontScope, err := app.models.Permissions.HasPermission(data.PermFrontSignIn, user.Roles)
			if err != nil {
				return app.ErrInternalServer(err, "[withAuthentication] failed to check permissions for user", ctx.Request())
			}

			isDashboardScope, err := app.models.Permissions.HasPermission(data.PermDashboardSignIn, user.Roles)
			if err != nil {
				return app.ErrInternalServer(err, "[withAuthentication] failed to check permissions for user", ctx.Request())
			}

			switch {
			case isFrontScope && isDashboardScope:
				sessionScope = SessionScopeAll
			case isFrontScope:
				sessionScope = SessionScopeFront
			case isDashboardScope:
				sessionScope = SessionScopeDashboard
			default:
				sessionScope = SessionScopeAnonymus
			}

			app.contextSetSession(ctx, user, authToken, sessionScope)
			return next(ctx)
		}
	}
}

func (app *application) withRequireAuthentication() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			session := app.contextGetSession(ctx)
			user := session.User

			if user.IsAnonymous() {
				return app.ErrAuthenticationRequired()
			}
			return next(ctx)
		}
	}
}

func (app *application) withRequireVerifiedUser() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			session := app.contextGetSession(ctx)
			user := session.User

			if user.IsAnonymous() {
				return app.ErrAuthenticationRequired()
			}

			if !user.IsVerified() {
				return app.ErrVerifiedUserRequired()
			}
			return next(ctx)
		}
	}
}

func (app *application) withRequiredPermission(permission data.PermissionType) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			session := app.contextGetSession(ctx)
			user := session.User

			hasPermission, err := app.models.Permissions.HasPermission(permission, user.Roles)
			if err != nil {
				return app.ErrInternalServer(err, "[withRequiredPermission] failed to check permissions", ctx.Request())
			}

			if !hasPermission {
				return app.ErrHasNoPermission()
			}

			return next(ctx)
		}
	}
}
