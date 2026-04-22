package main

import (
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardSignInHandler godoc
// @Summary     Sign in (dashboard)
// @Description Authenticate as dashboard user
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.SignInDTO true "Sign in payload"
// @Success     200 {object} swaggerSignInResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/signin [post]
func (app *application) dashboardSignInHandler(ctx *echo.Context) error {
	return app.signinHelper(ctx, data.PermDashboardSignIn)
}
