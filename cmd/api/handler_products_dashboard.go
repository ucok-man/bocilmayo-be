package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func (app *application) dashboardCreateProductHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateProductDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	// Validate product category exists
	_, err := app.models.ProductCategories.GetOneByID(input.ProductCategoryID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"product_category_id": "product category not found"})
		default:
			return app.ErrInternalServer(err, "[dashboardCreateProductHandler] failed to validate product category", ctx.Request())
		}
	}

	// Validate product provider exists
	_, err = app.models.ProductProviders.GetOneByID(input.ProviderID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"provider_id": "product provider not found"})
		default:
			return app.ErrInternalServer(err, "[dashboardCreateProductHandler] failed to validate product provider", ctx.Request())
		}
	}

	product := &data.Product{
		Name:              input.Name,
		SKU:               input.SKU,
		Icon:              input.Icon,
		PriceNonMember:    input.PriceNonMember,
		PriceMember:       input.PriceMember,
		ProviderID:        input.ProviderID,
		GameID:            input.GameID,
		ProductCategoryID: input.ProductCategoryID,
	}

	if err := app.models.Products.InsertOne(product); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateProductHandler] failed to insert product", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"product": product})
}

func (app *application) dashboardPatchProductHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product id")
	}

	product, err := app.models.Products.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductHandler] failed to get product", ctx.Request())
		}
	}

	var input dto.DashboardPatchProductDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.SKU == nil && input.Icon == nil &&
		input.PriceNonMember == nil && input.PriceMember == nil &&
		input.ProviderID == nil && input.GameID == nil && input.ProductCategoryID == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	// Validate product category exists if provided
	if input.ProductCategoryID != nil {
		_, err := app.models.ProductCategories.GetOneByID(*input.ProductCategoryID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"product_category_id": "product category not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchProductHandler] failed to validate product category", ctx.Request())
			}
		}
	}

	// Validate product provider exists if provided
	if input.ProviderID != nil {
		_, err := app.models.ProductProviders.GetOneByID(*input.ProviderID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"provider_id": "product provider not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchProductHandler] failed to validate product provider", ctx.Request())
			}
		}
	}

	if input.Icon != nil {
		product.Icon = *input.Icon
	}
	if input.PriceNonMember != nil {
		product.PriceNonMember = *input.PriceNonMember
	}
	if input.PriceMember != nil {
		product.PriceMember = *input.PriceMember
	}
	if input.ProviderID != nil {
		product.ProviderID = *input.ProviderID
	}
	if input.GameID != nil {
		product.GameID = *input.GameID
	}
	if input.ProductCategoryID != nil {
		product.ProductCategoryID = *input.ProductCategoryID
	}

	if err := app.models.Products.UpdateOne(product); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchProductHandler] failed to update product", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product updated successfully"})
}

func (app *application) dashboardDeleteProductHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid product id")
	}

	err = app.models.Products.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteProductHandler] failed to remove product", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Product removed successfully"})
}
