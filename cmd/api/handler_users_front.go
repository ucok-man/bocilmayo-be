package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) frontGetOneOwnProfileHandler(ctx *echo.Context) error {
	currentUser := app.contextGetUser(ctx)
	if currentUser.IsAnonymous() {
		return app.ErrAuthenticationRequired()
	}

	return ctx.JSON(http.StatusOK, envelope{"user": currentUser})
}

func (app *application) frontPatchUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		return app.ErrBadRequest("invalid user ID")
	}

	user, err := app.models.Users.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundResource()
		default:
			return app.ErrInternalServer(err, "[frontPatchUserHandler] failed to get user by ID", ctx.Request())
		}
	}

	var dto dto.FrontPatchUserDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	if dto.Username != nil {
		user.Username = *dto.Username
	}
	if dto.Image != nil {
		user.Image = *dto.Image
	}
	if dto.PhoneNumber != nil {
		user.PhoneNumber = *dto.PhoneNumber
	}
	if dto.CountryCode != nil {
		user.CountryCode = *dto.CountryCode
	}

	err = app.models.Users.UpdateOne(user)
	if err != nil {
		return app.ErrInternalServer(err, "failed to update user", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User updated successfully"})
}
