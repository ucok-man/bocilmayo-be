package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
)

func (app *application) frontPatchUserHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)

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

	err := app.models.Users.UpdateOne(user)
	if err != nil {
		return app.ErrInternalServer(err, "failed to update user", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User updated successfully"})
}
