package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardCreateBannerHandler godoc
// @Summary     Create banner
// @Description Create a new banner
// @Tags        Banners
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateBannerDTO true "Create banner payload"
// @Success     201 {object} swaggerBannerResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/banners [post]
func (app *application) dashboardCreateBannerHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateBannerDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	banner := &data.Banner{
		Title:    strings.TrimSpace(input.Title),
		ImageURL: strings.TrimSpace(input.ImageURL),
	}

	if err := app.models.Banners.InsertOne(banner); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateBannerHandler] failed to insert banner", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"banner": banner})
}

// dashboardPatchBannerHandler godoc
// @Summary     Update banner
// @Description Update banner by ID
// @Tags        Banners
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Banner ID"
// @Param       body body dto.DashboardPatchBannerDTO true "Patch banner payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/banners/{id} [patch]
func (app *application) dashboardPatchBannerHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid banner id")
	}

	banner, err := app.models.Banners.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchBannerHandler] failed to get banner", ctx.Request())
		}
	}

	var input dto.DashboardPatchBannerDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Title == nil && input.ImageURL == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Title != nil {
		banner.Title = strings.TrimSpace(*input.Title)
	}
	if input.ImageURL != nil {
		banner.ImageURL = strings.TrimSpace(*input.ImageURL)
	}

	if err := app.models.Banners.UpdateOne(banner); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchBannerHandler] failed to update banner", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Banner updated successfully"})
}

// dashboardDeleteBannerHandler godoc
// @Summary     Delete banner
// @Description Soft delete banner by ID
// @Tags        Banners
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Banner ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/banners/{id} [delete]
func (app *application) dashboardDeleteBannerHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid banner id")
	}

	err = app.models.Banners.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteBannerHandler] failed to remove banner", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Banner removed successfully"})
}

// dashboardRestoreBannerHandler godoc
// @Summary     Restore banner
// @Description Restore inactive banner by ID
// @Tags        Banners
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Banner ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/banners/{id}/restore [patch]
func (app *application) dashboardRestoreBannerHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid banner id")
	}

	banner, err := app.models.Banners.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreBannerHandler] failed to get banner", ctx.Request())
		}
	}

	if banner.IsActive {
		return app.ErrFailedValidation(envelope{"banner": "banner is already active"})
	}

	err = app.models.Banners.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"banner": "banner is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreBannerHandler] failed to restore banner", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Banner restored successfully"})
}
