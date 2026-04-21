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

func (app *application) dashboardGetOneIdOrderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid order id")
	}

	order, err := app.models.Orders.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardGetOneIdOrderHandler] failed to get order by id", ctx.Request())
		}
	}

	order.OrderPayment.PaymentData = nil
	order.OrderProvider.Data = nil

	return ctx.JSON(http.StatusOK, envelope{
		"order": order,
	})
}

func (app *application) dashboardGetAllOrdersHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)
	if user.IsAnonymous() {
		return app.ErrAuthenticationRequired()
	}

	var input dto.CommonGetAllOrdersQueryDTO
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

	if input.UserID != nil && *input.UserID != user.ID {
		return app.ErrForbidden()
	}

	filters := make([]data.Filter, 0)
	if input.UserID != nil {
		filters = append(filters, data.Filter{
			Field:    "user_id",
			Operator: "=",
			Value:    *input.UserID,
		})
	}
	if input.IsActive != nil {
		filters = append(filters, data.Filter{
			Field:    "is_active",
			Operator: "=",
			Value:    *input.IsActive,
		})
	}
	if input.Status != "" {
		filters = append(filters, data.Filter{
			Field:    "status",
			Operator: "=",
			Value:    data.OrderStatus(input.Status),
		})
	}
	if input.Provider != "" {
		filters = append(filters, data.Filter{
			Field:    "provider",
			Operator: "=",
			Value:    input.Provider,
		})
	}

	orders, metadata, err := app.models.Orders.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[dashboardGetAllOrdersHandler] failed to get orders", ctx.Request())
	}

	for _, order := range orders {
		if order != nil && order.OrderPayment != nil {
			order.OrderPayment.PaymentData = app.sanitizePaymentDataForResponse(order.OrderPayment.PaymentData)
		}
	}

	return ctx.JSON(http.StatusOK, envelope{
		"orders":   orders,
		"metadata": metadata,
	})
}

func (app *application) dashboardPatchOrderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid order id")
	}

	order, err := app.models.Orders.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchOrderHandler] failed to get order", ctx.Request())
		}
	}

	var input dto.DashboardPatchOrderDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Status == nil && input.Note == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Status != nil {
		order.Status = data.OrderStatus(*input.Status)
	}

	if input.Note != nil {
		order.Note = *input.Note
	}

	if err := app.models.Orders.UpdateOne(order); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchOrderHandler] failed to update order", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Order updated successfully"})
}

func (app *application) dashboardDeleteOrderHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid order id")
	}

	if err := app.models.Orders.DeleteOneSoft(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteOrderHandler] failed to remove order", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Order removed successfully"})
}
