package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// healthcheckHandler godoc
// @Summary     Health check
// @Description Returns API availability status and system info
// @Tags        System
// @Produce     json
// @Success     200 {object} swaggerHealthcheckResponse
// @Router      /healthcheck [get]
func (app *application) healthcheckHandler(ctx *echo.Context) error {
	env := envelope{
		"status": "available",
		"system_info": map[string]any{
			"environment": app.config.Env,
			"version":     VERSION,
		},
	}

	return ctx.JSON(http.StatusOK, &env)
}
