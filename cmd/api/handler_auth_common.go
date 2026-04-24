package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) signinHelper(ctx *echo.Context, permission data.PermissionType) error {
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

	token, err := app.models.Tokens.NewRandomToken(user.ID, 24*time.Hour, data.ScopeAuthentication)
	if err != nil {
		return app.ErrInternalServer(err, "[signinHelper] failed to create authentication token", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{
		"user_id":              user.ID,
		"username":             user.Username,
		"authentication_token": token.Value,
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
func (app *application) signOutHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)

	err := app.models.Tokens.DeleteManyForUser(data.ScopeAuthentication, user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[signOutHandler] failed to delete authentication tokens for user", ctx.Request())
	}

	return ctx.NoContent(http.StatusOK)
}
