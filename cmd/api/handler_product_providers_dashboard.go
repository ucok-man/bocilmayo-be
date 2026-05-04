package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardCreateProductProviderHandler godoc
// @Summary     Create product provider
// @Description Create a new product provider
// @Tags        Product Providers
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateProductProviderDTO true "Create product provider payload"
// @Success     201 {object} swaggerProductProviderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-providers [post]
func (app *application) dashboardCreateProductProviderHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateProductProviderDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	provider := &data.ProductProvider{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := app.models.ProductProviders.InsertOne(provider); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateProductProviderHandler] failed to insert product provider", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"product_provider": provider})
}

// dashboardPatchProductProviderHandler godoc
// @Summary     Update product provider
// @Description Update product provider by ID
// @Tags        Product Providers
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Provider ID"
// @Param       body body dto.DashboardPatchProductProviderDTO true "Patch product provider payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-providers/{id} [patch]
func (app *application) dashboardPatchProductProviderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product provider id")
	}

	provider, err := app.models.ProductProviders.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductProviderHandler] failed to get product provider", ctx.Request())
		}
	}

	var input dto.DashboardPatchProductProviderDTO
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
		provider.Name = *input.Name
	}
	if input.Description != nil {
		provider.Description = *input.Description
	}

	if err := app.models.ProductProviders.UpdateOne(provider); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductProviderHandler] failed to update product provider", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product provider updated successfully"})
}

// dashboardDeleteProductProviderHandler godoc
// @Summary     Delete product provider
// @Description Soft delete product provider by ID
// @Tags        Product Providers
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Provider ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-providers/{id} [delete]
func (app *application) dashboardDeleteProductProviderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product provider id")
	}

	err = app.models.ProductProviders.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteProductProviderHandler] failed to remove product provider", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product provider removed successfully"})
}

// dashboardRestoreProductProviderHandler godoc
// @Summary     Restore product provider
// @Description Restore inactive product provider by ID
// @Tags        Product Providers
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Provider ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-providers/{id}/restore [patch]
func (app *application) dashboardRestoreProductProviderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product provider id")
	}

	provider, err := app.models.ProductProviders.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreProductProviderHandler] failed to get product provider", ctx.Request())
		}
	}

	if provider.IsActive {
		return app.ErrFailedValidation(envelope{"product_provider": "product provider is already active"})
	}

	err = app.models.ProductProviders.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"product_provider": "product provider is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreProductProviderHandler] failed to restore product provider", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product provider restored successfully"})
}
