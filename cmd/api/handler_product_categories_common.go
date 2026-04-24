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

// commonGetManyProductCategoriesHandler godoc
// @Summary     Get many product categories
// @Description List product categories with filter and pagination
// @Tags        Product Categories
// @Produce     json
// @Success     200 {object} swaggerProductCategoriesResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /product-categories [get]
// @Router      /dashboard/product-categories [get]
func (app *application) commonGetManyProductCategoriesHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllProductCategoriesQueryDTO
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

	categories, metadata, err := app.models.ProductCategories.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyProductCategoriesHandler] failed to get product categories", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{
		"product_categories": categories,
		"metadata":           metadata,
	})
}

// commonGetOneProductCategoryHandler godoc
// @Summary     Get one product category
// @Description Get product category detail by ID
// @Tags        Product Categories
// @Produce     json
// @Param       id path int true "Product Category ID"
// @Success     200 {object} swaggerProductCategoryResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /product-categories/{id} [get]
// @Router      /dashboard/product-categories/{id} [get]
func (app *application) commonGetOneProductCategoryHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[commonGetOneProductCategoryHandler] failed to get product category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"product_category": category})
}
