package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardCreateGameGenreHandler godoc
// @Summary     Create game genre
// @Description Create a new game genre
// @Tags        Game Genres
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateGameGenreDTO true "Create game genre payload"
// @Success     201 {object} swaggerGameGenreResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-genres [post]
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

// dashboardPatchGameGenreHandler godoc
// @Summary     Update game genre
// @Description Update game genre by ID
// @Tags        Game Genres
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Genre ID"
// @Param       body body dto.DashboardPatchGameGenreDTO true "Patch game genre payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-genres/{id} [patch]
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

// dashboardDeleteGameGenreHandler godoc
// @Summary     Delete game genre
// @Description Soft delete game genre by ID
// @Tags        Game Genres
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Genre ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-genres/{id} [delete]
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

// dashboardRestoreGameGenreHandler godoc
// @Summary     Restore game genre
// @Description Restore inactive game genre by ID
// @Tags        Game Genres
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Genre ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-genres/{id}/restore [patch]
func (app *application) dashboardRestoreGameGenreHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[dashboardRestoreGameGenreHandler] failed to get game genre", ctx.Request())
		}
	}

	if genre.IsActive {
		return app.ErrFailedValidation(envelope{"game_genre": "game genre is already active"})
	}

	err = app.models.GameGenres.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"game_genre": "game genre is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreGameGenreHandler] failed to restore game genre", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game genre restored successfully"})
}
