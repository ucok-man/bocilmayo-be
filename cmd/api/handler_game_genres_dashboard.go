package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) dashboardCreateGameGenreHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateGameGenreDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	genre := &data.GameGenre{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := app.models.GameGenres.InsertOne(genre); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameGenreHandler] failed to insert game genre", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"game_genre": genre})
}

func (app *application) dashboardPatchGameGenreHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game genre id")
	}

	genre, err := app.models.GameGenres.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameGenreHandler] failed to get game genre", ctx.Request())
		}
	}

	var input dto.DashboardPatchGameGenreDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Description == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Name != nil {
		genre.Name = *input.Name
	}
	if input.Description != nil {
		genre.Description = *input.Description
	}

	if err := app.models.GameGenres.UpdateOne(genre); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameGenreHandler] failed to update game genre", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game genre updated successfully"})
}

func (app *application) dashboardDeleteGameGenreHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game genre id")
	}

	err = app.models.GameGenres.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteGameGenreHandler] failed to remove game genre", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game genre removed successfully"})
}
