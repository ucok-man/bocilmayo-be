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

// commonGetManyProductsHandler godoc
// @Summary     Get many products
// @Description List products with filter and pagination
// @Tags        Products
// @Produce     json
// @Success     200 {object} swaggerProductsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /products [get]
// @Router      /dashboard/products [get]
func (app *application) commonGetManyProductsHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllProductsQueryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	page := 1
	if input.Page != nil {
		page = *input.Page
	}

	pageSize := 10
	if input.PageSize != nil {
		pageSize = *input.PageSize
	}

	sortField := "created_at"
	if input.SortField != "" {
		sortField = input.SortField
	}

	sortDirection := "desc"
	if input.SortDirection != "" {
		sortDirection = input.SortDirection
	}

	filters := make([]data.Filter, 0)
	if input.IsActive != nil {
		filters = append(filters, data.Filter{
			Field:    "is_active",
			Operator: "=",
			Value:    *input.IsActive,
		})
	}
	if input.GameID != nil {
		filters = append(filters, data.Filter{
			Field:    "game_id",
			Operator: "=",
			Value:    *input.GameID,
		})
	}
	if input.ProviderID != nil {
		filters = append(filters, data.Filter{
			Field:    "provider_id",
			Operator: "=",
			Value:    *input.ProviderID,
		})
	}
	if input.ProductCategoryID != nil {
		filters = append(filters, data.Filter{
			Field:    "product_category_id",
			Operator: "=",
			Value:    *input.ProductCategoryID,
		})
	}

	products, metadata, err := app.models.Products.GetMany(data.QueryOptions{
		Search: strings.TrimSpace(input.Search),
		Pagination: data.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		Sort: data.Sort{
			Field:     sortField,
			Direction: sortDirection,
		},
		Filters:          filters,
		BypassPagination: input.BypassPagination != nil && *input.BypassPagination,
	})
	if err != nil {
		return app.ErrInternalServer(err, "[commonGetManyProductsHandler] failed to get products", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"products": products, "metadata": metadata})
}

// commonGetOneProductHandler godoc
// @Summary     Get one product
// @Description Get product detail by ID
// @Tags        Products
// @Produce     json
// @Param       id path int true "Product ID"
// @Success     200 {object} swaggerProductResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /products/{id} [get]
// @Router      /dashboard/products/{id} [get]
func (app *application) commonGetOneProductHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[commonGetOneProductHandler] failed to get product", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"product": product})
}
