package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardCreateGameCategoryHandler godoc
// @Summary     Create game category
// @Description Create a new game category
// @Tags        Game Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateGameCategoryDTO true "Create game category payload"
// @Success     201 {object} swaggerGameCategoryResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-categories [post]
func (app *application) dashboardCreateGameCategoryHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateGameCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	category := &data.GameCategory{
		Name:        input.Name,
		Description: input.Description,
		SortOrder:   input.SortOrder,
	}

	if err := app.models.GameCategories.InsertOne(category); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameCategoryHandler] failed to insert game category", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"game_category": category})
}

// dashboardPatchGameCategoryHandler godoc
// @Summary     Update game category
// @Description Update game category by ID
// @Tags        Game Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Category ID"
// @Param       body body dto.DashboardPatchGameCategoryDTO true "Patch game category payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-categories/{id} [patch]
func (app *application) dashboardPatchGameCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game category id")
	}

	category, err := app.models.GameCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameCategoryHandler] failed to get game category", ctx.Request())
		}
	}

	var input dto.DashboardPatchGameCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Description == nil && input.SortOrder == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Name != nil {
		category.Name = *input.Name
	}
	if input.Description != nil {
		category.Description = *input.Description
	}
	if input.SortOrder != nil {
		category.SortOrder = *input.SortOrder
	}

	if err := app.models.GameCategories.UpdateOne(category); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameCategoryHandler] failed to update game category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game category updated successfully"})
}

// dashboardDeleteGameCategoryHandler godoc
// @Summary     Delete game category
// @Description Soft delete game category by ID
// @Tags        Game Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-categories/{id} [delete]
func (app *application) dashboardDeleteGameCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game category id")
	}

	err = app.models.GameCategories.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteGameCategoryHandler] failed to remove game category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game category removed successfully"})
}

// dashboardRestoreGameCategoryHandler godoc
// @Summary     Restore game category
// @Description Restore inactive game category by ID
// @Tags        Game Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/game-categories/{id}/restore [patch]
func (app *application) dashboardRestoreGameCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game category id")
	}

	category, err := app.models.GameCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreGameCategoryHandler] failed to get game category", ctx.Request())
		}
	}

	if category.IsActive {
		return app.ErrFailedValidation(envelope{"game_category": "game category is already active"})
	}

	err = app.models.GameCategories.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"game_category": "game category is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreGameCategoryHandler] failed to restore game category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game category restored successfully"})
}
