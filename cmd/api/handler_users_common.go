package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) commonGetOneUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid user id")
	}

	user, err := app.models.Users.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneUserHandler] failed to get user", ctx.Request())
		}
	}

	user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[commonGetOneUserHandler] failed to get roles for user", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"user": user})
}
