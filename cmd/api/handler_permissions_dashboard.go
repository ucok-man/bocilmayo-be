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

// dashboardGetManyPermissionsHandler godoc
// @Summary     Get many permissions
// @Description List permissions with filter and pagination
// @Tags        Permissions
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerPermissionsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/permissions [get]
func (app *application) dashboardGetManyPermissionsHandler(ctx *echo.Context) error {
	var input dto.DashboardGetManyPermissionsQueryDTO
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

	permissions, err := app.models.Permissions.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[dashboardGetManyPermissionsHandler] failed to get permissions", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"permissions": permissions})
}

// dashboardGetOnePermissionHandler godoc
// @Summary     Get one permission
// @Description Get permission detail by ID
// @Tags        Permissions
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Permission ID"
// @Success     200 {object} swaggerPermissionResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/permissions/{id} [get]
func (app *application) dashboardGetOnePermissionHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid permission id")
	}

	permission, err := app.models.Permissions.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardGetOnePermissionHandler] failed to get permission", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"permission": permission})
}
