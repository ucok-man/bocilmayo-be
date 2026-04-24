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

// commonGetManyPaymentMethodsHandler godoc
// @Summary     Get many payment methods
// @Description List payment methods with filter and pagination
// @Tags        Payment Methods
// @Produce     json
// @Success     200 {object} swaggerPaymentMethodsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /payment-methods [get]
// @Router      /dashboard/payment-methods [get]
func (app *application) commonGetManyPaymentMethodsHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllPaymentMethodsQueryDTO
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
	if input.PaymentMethodCategoryID != nil {
		filters = append(filters, data.Filter{
			Field:    "payment_method_category_id",
			Operator: "=",
			Value:    *input.PaymentMethodCategoryID,
		})
	}
	if input.Provider != "" {
		filters = append(filters, data.Filter{
			Field:    "provider",
			Operator: "=",
			Value:    data.PaymentMethodProvider(input.Provider),
		})
	}

	paymentMethods, metadata, err := app.models.PaymentMethods.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyPaymentMethodsHandler] failed to get payment methods", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"payment_methods": paymentMethods, "metadata": metadata})
}

// commonGetOnePaymentMethodHandler godoc
// @Summary     Get one payment method
// @Description Get payment method detail by ID
// @Tags        Payment Methods
// @Produce     json
// @Param       id path int true "Payment Method ID"
// @Success     200 {object} swaggerPaymentMethodResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /payment-methods/{id} [get]
// @Router      /dashboard/payment-methods/{id} [get]
func (app *application) commonGetOnePaymentMethodHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method id")
	}

	paymentMethod, err := app.models.PaymentMethods.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOnePaymentMethodHandler] failed to get payment method", ctx.Request())
		}
	}

	paymentMethod.PaymentMethodCategory, err = app.models.PaymentMethodCategories.GetOneForPaymentMethod(paymentMethod.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOnePaymentMethodHandler] failed to get payment method category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"payment_method": paymentMethod})
}

// commonGetManyPaymentMethodCategoriesHandler godoc
// @Summary     Get many payment method categories
// @Description List payment method categories with filter and pagination
// @Tags        Payment Method Categories
// @Produce     json
// @Success     200 {object} swaggerPaymentMethodCategoriesResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/payment-method-categories [get]
func (app *application) commonGetManyPaymentMethodCategoriesHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllPaymentMethodCategoriesQueryDTO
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
	}

	categories, metadata, err := app.models.PaymentMethodCategories.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyPaymentMethodCategoriesHandler] failed to get payment method categories", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"payment_method_categories": categories, "metadata": metadata})
}

// commonGetOnePaymentMethodCategoryHandler godoc
// @Summary     Get one payment method category
// @Description Get payment method category detail by ID
// @Tags        Payment Method Categories
// @Produce     json
// @Param       id path int true "Payment Method Category ID"
// @Success     200 {object} swaggerPaymentMethodCategoryResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/payment-method-categories/{id} [get]
func (app *application) commonGetOnePaymentMethodCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method category id")
	}

	category, err := app.models.PaymentMethodCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOnePaymentMethodCategoryHandler] failed to get payment method category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"payment_method_category": category})
}
