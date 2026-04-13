package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) dashboardPatchUserHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)

	var input dto.DashboardPatchUserDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Username == nil && input.Image == nil && input.PhoneNumber == nil && input.CountryCode == nil && input.Password == nil && input.Roles == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Username != nil {
		user.Username = *input.Username
	}
	if input.Image != nil {
		user.Image = *input.Image
	}
	if input.PhoneNumber != nil {
		user.PhoneNumber = *input.PhoneNumber
	}
	if input.CountryCode != nil {
		user.CountryCode = *input.CountryCode
	}
	if input.Password != nil {
		if err := user.SetPassword(*input.Password); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to hash password", ctx.Request())
		}
	}

	if input.Roles != nil {
		roles := make([]data.RoleType, 0, len(*input.Roles))
		for _, role := range *input.Roles {
			roles = append(roles, data.RoleType(role))
		}

		if err := app.models.Roles.ReplaceManyForUser(user.ID, roles); err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"roles": "one or more roles not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to update roles", ctx.Request())
			}
		}
	}

	if err := app.models.Users.UpdateOne(user); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateUsername):
			return app.ErrDuplicateUsername()
		case errors.Is(err, data.ErrDuplicatePhoneNumber):
			return app.ErrDuplicatePhoneNumber()
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to update user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User updated successfully"})
}

func (app *application) dashboardRemoveUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid user id")
	}

	err = app.models.Users.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRemoveUserHandler] failed to remove user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User removed successfully"})
}
