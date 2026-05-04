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

// dashboardGetAllTopupsHandler godoc
// @Summary     Get all topups (dashboard)
// @Description List topups from dashboard with filter and pagination
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerTopupsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/topups [get]
func (app *application) dashboardGetAllTopupsHandler(ctx *echo.Context) error {
	var input dto.DashboardGetAllTopupsQueryDTO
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
	if input.Status != "" {
		filters = append(filters, data.Filter{
			Field:    "status",
			Operator: "=",
			Value:    data.TopupStatus(input.Status),
		})
	}
	if input.UserID != nil {
		filters = append(filters, data.Filter{
			Field:    "user_id",
			Operator: "=",
			Value:    *input.UserID,
		})
	}
	if input.Provider != "" {
		filters = append(filters, data.Filter{
			Field:    "provider",
			Operator: "=",
			Value:    input.Provider,
		})
	}

	topups, metadata, err := app.models.Topups.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[dashboardGetAllTopupsHandler] failed to get topups", ctx.Request())
	}

	for _, topup := range topups {
		if topup != nil && topup.TopupPayment != nil {
			topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
		}
	}

	return ctx.JSON(http.StatusOK, envelope{
		"topups":   topups,
		"metadata": metadata,
	})
}

// dashboardGetOneIdTopupHandler godoc
// @Summary     Get topup by ID (dashboard)
// @Description Get topup detail by numeric ID for dashboard
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Topup ID"
// @Success     200 {object} swaggerTopupResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/topups/{id} [get]
func (app *application) dashboardGetOneIdTopupHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid topup id")
	}

	topup, err := app.models.Topups.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardGetOneIdTopupHandler] failed to get topup by id", ctx.Request())
		}
	}

	if topup.TopupPayment != nil {
		topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
	}

	return ctx.JSON(http.StatusOK, envelope{"topup": topup})
}

// dashboardPatchTopupHandler godoc
// @Summary     Update topup
// @Description Update topup status or note from dashboard
// @Tags        Topups
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Topup ID"
// @Param       body body dto.DashboardPatchTopupDTO true "Patch topup payload"
// @Success     200 {object} swaggerTopupResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/topups/{id} [patch]
func (app *application) dashboardPatchTopupHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid topup id")
	}

	topup, err := app.models.Topups.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchTopupHandler] failed to get topup", ctx.Request())
		}
	}

	var input dto.DashboardPatchTopupDTO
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
		topup.Status = data.TopupStatus(*input.Status)
	}

	if input.Note != nil {
		topup.Note = strings.TrimSpace(*input.Note)
	}

	if err := app.models.Topups.UpdateOne(topup); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchTopupHandler] failed to update topup", ctx.Request())
		}
	}

	if topup.TopupPayment != nil {
		topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
	}

	return ctx.JSON(http.StatusOK, envelope{"topup": topup})
}

// dashboardDeleteTopupHandler godoc
// @Summary     Delete topup
// @Description Soft delete topup by ID from dashboard
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Topup ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/topups/{id} [delete]
func (app *application) dashboardDeleteTopupHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid topup id")
	}

	if err := app.models.Topups.DeleteOneSoft(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteTopupHandler] failed to remove topup", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Topup removed successfully"})
}

// dashboardRestoreTopupHandler godoc
// @Summary     Restore topup
// @Description Restore inactive topup by ID from dashboard
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Topup ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/topups/{id}/restore [patch]
func (app *application) dashboardRestoreTopupHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid topup id")
	}

	topup, err := app.models.Topups.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreTopupHandler] failed to get topup", ctx.Request())
		}
	}

	if topup.IsActive {
		return app.ErrFailedValidation(envelope{"topup": "topup is already active"})
	}

	if err := app.models.Topups.RestoreOneSoft(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"topup": "topup is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreTopupHandler] failed to restore topup", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Topup restored successfully"})
}
