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

// dashboardGetOneIdOrderHandler godoc
// @Summary     Get order by ID (dashboard)
// @Description Get order detail by numeric ID for dashboard
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Order ID"
// @Success     200 {object} swaggerOrderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/orders/{id} [get]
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

// dashboardGetAllOrdersHandler godoc
// @Summary     Get all orders (dashboard)
// @Description List orders from dashboard with filter and pagination
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerOrdersResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/orders [get]
func (app *application) dashboardGetAllOrdersHandler(ctx *echo.Context) error {
	session := app.contextGetSession(ctx)
	user := session.User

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
	if input.OrderProvider != "" {
		filters = append(filters, data.Filter{
			Field:    "order_provider",
			Operator: "=",
			Value:    strings.ToLower(input.OrderProvider),
		})
	}
	if input.PaymentProvider != "" {
		filters = append(filters, data.Filter{
			Field:    "payment_provider",
			Operator: "=",
			Value:    strings.ToLower(input.PaymentProvider),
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

// dashboardPatchOrderHandler godoc
// @Summary     Update order
// @Description Update order status or note from dashboard
// @Tags        Orders
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Order ID"
// @Param       body body dto.DashboardPatchOrderDTO true "Patch order payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/orders/{id} [patch]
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

// dashboardDeleteOrderHandler godoc
// @Summary     Delete order
// @Description Soft delete order by ID from dashboard
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Order ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/orders/{id} [delete]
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

// dashboardRestoreOrderHandler godoc
// @Summary     Restore order
// @Description Restore inactive order by ID from dashboard
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Order ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/orders/{id}/restore [patch]
func (app *application) dashboardRestoreOrderHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[dashboardRestoreOrderHandler] failed to get order", ctx.Request())
		}
	}

	if order.IsActive {
		return app.ErrFailedValidation(envelope{"order": "order is already active"})
	}

	if err := app.models.Orders.RestoreOneSoft(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"order": "order is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreOrderHandler] failed to restore order", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Order restored successfully"})
}
