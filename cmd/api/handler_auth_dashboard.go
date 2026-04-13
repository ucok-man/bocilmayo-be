package main

import (
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) dashboardSignInHandler(ctx *echo.Context) error {
	return app.signinHelper(ctx, data.PermDashboardSignIn)
}
