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

// commonGetManyProductProvidersHandler godoc
// @Summary     Get many product providers
// @Description List product providers with filter and pagination
// @Tags        Product Providers
// @Produce     json
// @Success     200 {object} swaggerProductProvidersResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /product-providers [get]
// @Router      /dashboard/product-providers [get]
func (app *application) commonGetManyProductProvidersHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllProductProvidersQueryDTO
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

	providers, metadata, err := app.models.ProductProviders.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyProductProvidersHandler] failed to get product providers", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{
		"product_providers": providers,
		"metadata":          metadata,
	})
}

// commonGetOneProductProviderHandler godoc
// @Summary     Get one product provider
// @Description Get product provider detail by ID
// @Tags        Product Providers
// @Produce     json
// @Param       id path int true "Product Provider ID"
// @Success     200 {object} swaggerProductProviderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /product-providers/{id} [get]
// @Router      /dashboard/product-providers/{id} [get]
func (app *application) commonGetOneProductProviderHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[commonGetOneProductProviderHandler] failed to get product provider", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"product_provider": provider})
}
