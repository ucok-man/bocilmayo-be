package main

import (
	"errors"
	"strings"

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

func (app *application) withCheckAuthentication() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			ctx.Response().Header().Add("Vary", "Authorization")

			// Check for the presence of the Authorization header and extract the token, if present. If no header is provided, set the user in the context to an anonymous user and allow the request to proceed.
			authHeader := ctx.Request().Header.Get("Authorization")
			if authHeader == "" {
				app.contextSetUser(ctx, data.AnonymousUser)
				return next(ctx)
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				return app.ErrInvalidAuthenticationToken()
			}

			tokenValue := parts[1]

			user, err := app.models.Users.GetOneForToken(data.ScopeAuthentication, tokenValue)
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

			app.contextSetUser(ctx, user)
			return next(ctx)
		}
	}
}

func (app *application) withRequeireAuthentication() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			user := app.contextGetUser(ctx)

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
			user := app.contextGetUser(ctx)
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
			user := app.contextGetUser(ctx)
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
