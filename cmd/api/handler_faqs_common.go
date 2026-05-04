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

// commonGetManyFAQsHandler godoc
// @Summary     Get many FAQs
// @Description List FAQs with filter and pagination
// @Tags        FAQs
// @Produce     json
// @Success     200 {object} swaggerFaqsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /faqs [get]
func (app *application) commonGetManyFaqsHandler(ctx *echo.Context) error {
	var input dto.FrontGetManyFaqsQueryDTO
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
	} else {
		filters = append(filters, data.Filter{
			Field:    "is_active",
			Operator: "=",
			Value:    true,
		})
	}
	if input.CategoryID != nil {
		filters = append(filters, data.Filter{
			Field:    "category_id",
			Operator: "=",
			Value:    *input.CategoryID,
		})
	}

	faqs, metadata, err := app.models.FAQs.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyFaqsHandler] failed to get faqs", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"faqs": faqs, "metadata": metadata})
}

// commonGetOneFaqHandler godoc
// @Summary     Get one FAQ
// @Description Get FAQ detail by ID
// @Tags        FAQs
// @Produce     json
// @Param       id path int true "FAQ ID"
// @Success     200 {object} swaggerFaqResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /faqs/{id} [get]
func (app *application) commonGetOneFaqHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq id")
	}

	faq, err := app.models.FAQs.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneFaqHandler] failed to get faq", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"faq": faq})
}

// commonGetManyFaqCategoriesHandler godoc
// @Summary     Get many FAQ categories
// @Description List FAQ categories with filter and pagination
// @Tags        FAQ Categories
// @Produce     json
// @Success     200 {object} swaggerDataResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /faq-categories [get]
func (app *application) commonGetManyFaqCategoriesHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllFAQCategoriesQueryDTO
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

	sortField := "sort_order"
	if input.SortField != "" {
		sortField = input.SortField
	}

	sortDirection := "asc"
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
	} else {
		filters = append(filters, data.Filter{
			Field:    "is_active",
			Operator: "=",
			Value:    true,
		})
	}

	categories, metadata, err := app.models.FAQCategories.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyFaqCategoriesHandler] failed to get faq categories", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"faq_categories": categories, "metadata": metadata})
}

// commonGetOneFaqCategoryHandler godoc
// @Summary     Get one FAQ category
// @Description Get FAQ category detail by ID
// @Tags        FAQ Categories
// @Produce     json
// @Param       id path int true "FAQ Category ID"
// @Success     200 {object} swaggerDataResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /faq-categories/{id} [get]
func (app *application) commonGetOneFaqCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq category id")
	}

	category, err := app.models.FAQCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneFaqCategoryHandler] failed to get faq category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"faq_category": category})
}
