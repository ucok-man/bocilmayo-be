package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) signinHelper(
	ctx *echo.Context,
	permission data.PermissionType,
) error {
	var dto dto.SignInDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	user, err := app.models.Users.GetOneByUsername(dto.Username)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrInvalidCredentials()
		default:
			return app.ErrInternalServer(err, "[signinHelper] failed to get user by username", ctx.Request())
		}
	}

	user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[signinHelper] failed to get roles for user", ctx.Request())
	}

	pwMatch, err := user.Password.Matches(dto.Password)
	if err != nil {
		return app.ErrInternalServer(err, "[signinHelper] failed to compare password", ctx.Request())
	}

	if !pwMatch {
		return app.ErrInvalidCredentials()
	}

	// Check if has permission to sign in (e.g. check if user is active, or has "can_signin" permission)
	hasPermission, err := app.models.Permissions.HasPermission(permission, user.Roles)
	if err != nil {
		return app.ErrInternalServer(err, "[signinHelper] failed to check permissions", ctx.Request())
	}

	if !hasPermission {
		return app.ErrInvalidCredentials()
	}

	authToken, err := app.models.Tokens.NewRandomToken(user.ID, 24*time.Hour, data.ScopeAuthentication)
	if err != nil {
		return app.ErrInternalServer(err, "[signinHelper] failed to create authentication token", ctx.Request())
	}

	ctx.SetCookie(&http.Cookie{
		Name:     SESSION_COOKIE_NAME,
		Value:    authToken.ValuePlain,
		Expires:  authToken.Expiry,
		HttpOnly: true,
		Secure:   app.config.Env == "production",
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	if !user.IsVerified() {
		otpToken, err := app.models.Tokens.NewOTPToken(user.ID, 15*time.Minute, data.ScopeOTPActivation)
		if err != nil {
			app.logger.Error("failed to create activation OTP token", "error", err, "user_id", user.ID)
		}
		app.background(func() {
			res, err := app.fonnte.SendOTPMessage(user.PhoneNumber, user.CountryCode, otpToken.ValuePlain, data.ScopeOTPActivation)
			if err != nil {
				app.logger.Error("failed to send activation OTP message", "error", err, "response", res, "user_id", user.ID)
			}
		})
		return ctx.JSON(http.StatusOK, envelope{
			"user":    user,
			"message": "require account activation",
		})
	}

	return ctx.JSON(http.StatusOK, envelope{
		"user":    user,
		"message": "Sign in successful",
	})
}

// signOutHandler godoc
// @Summary     Sign out
// @Description Revoke the current authentication token
// @Tags        Auth
// @Produce     json
// @Security    BearerAuth
// @Success     200 {string} string "OK"
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /signout [post]
// @Router      /dashboard/signout [post]
func (app *application) commonSignOutHandler(ctx *echo.Context) error {
	session := app.contextGetSession(ctx)
	user := session.User

	err := app.models.Tokens.DeleteManyForUser(data.ScopeAuthentication, user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[signOutHandler] failed to delete authentication tokens for user", ctx.Request())
	}

	ctx.SetCookie(&http.Cookie{
		Name:     SESSION_COOKIE_NAME,
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   app.config.Env == "production",
		SameSite: http.SameSiteLaxMode,
	})

	return ctx.NoContent(http.StatusOK)
}

func (app *application) commonGetSessionHandler(ctx *echo.Context) error {
	session := app.contextGetSession(ctx)
	user := session.User

	if user.IsAnonymous() {
		return ctx.JSON(200, envelope{
			"authenticated": false,
			"session":       nil,
		})
	}

	// implement token rotation also if the current token is close to expiry (e.g. less than 1 hour remaining), issue a new token and set it in the cookie
	if time.Until(session.Token.Expiry) < time.Hour {
		newToken, err := app.models.Tokens.NewRandomToken(user.ID, 24*time.Hour, data.ScopeAuthentication)
		if err != nil {
			return app.ErrInternalServer(err, "[getSessionHandler] failed to create new authentication token", ctx.Request())
		}

		ctx.SetCookie(&http.Cookie{
			Name:     SESSION_COOKIE_NAME,
			Value:    newToken.ValuePlain,
			Expires:  newToken.Expiry,
			HttpOnly: true,
			Secure:   app.config.Env == "production",
			SameSite: http.SameSiteLaxMode,
		})
	}

	return ctx.JSON(200, envelope{
		"authenticated": true,
		"session":       session,
	})
}
