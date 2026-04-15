package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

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
