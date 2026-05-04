package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardCreateProductCategoryHandler godoc
// @Summary     Create product category
// @Description Create a new product category
// @Tags        Product Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateProductCategoryDTO true "Create product category payload"
// @Success     201 {object} swaggerProductCategoryResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-categories [post]
func (app *application) dashboardCreateProductCategoryHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateProductCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	category := &data.ProductCategory{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := app.models.ProductCategories.InsertOne(category); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateProductCategoryHandler] failed to insert product category", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"product_category": category})
}

// dashboardPatchProductCategoryHandler godoc
// @Summary     Update product category
// @Description Update product category by ID
// @Tags        Product Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Category ID"
// @Param       body body dto.DashboardPatchProductCategoryDTO true "Patch product category payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-categories/{id} [patch]
func (app *application) dashboardPatchProductCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product category id")
	}

	category, err := app.models.ProductCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductCategoryHandler] failed to get product category", ctx.Request())
		}
	}

	var input dto.DashboardPatchProductCategoryDTO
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
		category.Name = *input.Name
	}
	if input.Description != nil {
		category.Description = *input.Description
	}

	if err := app.models.ProductCategories.UpdateOne(category); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductCategoryHandler] failed to update product category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product category updated successfully"})
}

// dashboardDeleteProductCategoryHandler godoc
// @Summary     Delete product category
// @Description Soft delete product category by ID
// @Tags        Product Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-categories/{id} [delete]
func (app *application) dashboardDeleteProductCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product category id")
	}

	err = app.models.ProductCategories.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteProductCategoryHandler] failed to remove product category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product category removed successfully"})
}

// dashboardRestoreProductCategoryHandler godoc
// @Summary     Restore product category
// @Description Restore inactive product category by ID
// @Tags        Product Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Product Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/product-categories/{id}/restore [patch]
func (app *application) dashboardRestoreProductCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product category id")
	}

	category, err := app.models.ProductCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreProductCategoryHandler] failed to get product category", ctx.Request())
		}
	}

	if category.IsActive {
		return app.ErrFailedValidation(envelope{"product_category": "product category is already active"})
	}

	err = app.models.ProductCategories.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"product_category": "product category is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreProductCategoryHandler] failed to restore product category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product category restored successfully"})
}
