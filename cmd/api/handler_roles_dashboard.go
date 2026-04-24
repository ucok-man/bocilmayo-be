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

// dashboardGetOneRoleHandler godoc
// @Summary     Get one role
// @Description Get role detail by ID
// @Tags        Roles
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Role ID"
// @Success     200 {object} swaggerRoleResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles/{id} [get]
func (app *application) dashboardGetOneRoleHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid role id")
	}

	role, err := app.models.Roles.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardGetOneRoleHandler] failed to get role", ctx.Request())
		}
	}

	role.Permissions, err = app.models.Permissions.GetManyForRole(role.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetOneRoleHandler] failed to get permissions for role", ctx.Request())
	}

	// role.Users, err = app.models.Users.GetManyForRole(role.ID)
	// if err != nil {
	// 	return app.ErrInternalServer(err, "[dashboardGetOneRoleHandler] failed to get users for role", ctx.Request())
	// }

	return ctx.JSON(http.StatusOK, envelope{"role": role})
}

// dashboardGetManyRolesHandler godoc
// @Summary     Get many roles
// @Description List roles with filter and pagination
// @Tags        Roles
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerRolesResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles [get]
func (app *application) dashboardGetManyRolesHandler(ctx *echo.Context) error {
	var input dto.DashboardGetManyRolesQueryDTO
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

	roles, err := app.models.Roles.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[dashboardGetManyRolesHandler] failed to get roles", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"roles": roles})
}

// dashboardCreateRoleHandler godoc
// @Summary     Create role
// @Description Create a new role with permissions
// @Tags        Roles
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateRoleDTO true "Create role payload"
// @Success     201 {object} swaggerRoleResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles [post]
func (app *application) dashboardCreateRoleHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateRoleDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	permissions, err := app.models.Permissions.GetMany(data.QueryOptions{BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateRoleHandler] failed to get permissions", ctx.Request())
	}

	selectedPermissions, err := app.resolveRolePermissions(input.Permissions, permissions)
	if err != nil {
		return err
	}

	selectedPermissionIDs := app.permissionIDsFromPermissions(selectedPermissions)

	role := &data.Role{
		Name:        data.RoleType(input.Name),
		Description: input.Description,
	}

	if err := app.models.Roles.InsertOne(role); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateRole):
			return app.ErrDuplicateRole()
		default:
			return app.ErrInternalServer(err, "[dashboardCreateRoleHandler] failed to create role", ctx.Request())
		}
	}

	if err := app.models.Permissions.AssignManyForRole(role.ID, selectedPermissionIDs); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateRoleHandler] failed to assign permissions", ctx.Request())
	}

	role.Permissions = selectedPermissions

	return ctx.JSON(http.StatusCreated, envelope{"role": role})
}

// dashboardPatchRoleHandler godoc
// @Summary     Update role
// @Description Update role detail and permissions by ID
// @Tags        Roles
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Role ID"
// @Param       body body dto.DashboardPatchRoleDTO true "Patch role payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles/{id} [patch]
func (app *application) dashboardPatchRoleHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid role id")
	}

	role, err := app.models.Roles.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchRoleHandler] failed to get role", ctx.Request())
		}
	}

	var input dto.DashboardPatchRoleDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Description == nil && input.Permissions == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	var selectedPermissionIDs []int64
	if input.Permissions != nil {
		permissions, err := app.models.Permissions.GetMany(data.QueryOptions{BypassPagination: true})
		if err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchRoleHandler] failed to get permissions", ctx.Request())
		}

		selectedPermissions, err := app.resolveRolePermissions(*input.Permissions, permissions)
		if err != nil {
			return err
		}

		selectedPermissionIDs = app.permissionIDsFromPermissions(selectedPermissions)
	}

	if input.Name != nil {
		role.Name = data.RoleType(*input.Name)
	}
	if input.Description != nil {
		role.Description = *input.Description
	}

	if err := app.models.Roles.UpdateOne(role); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateRole):
			return app.ErrDuplicateRole()
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		case errors.Is(err, data.ErrNotPermittedToUpdate):
			return app.ErrForbidden(err.Error())
		default:
			return app.ErrInternalServer(err, "[dashboardPatchRoleHandler] failed to update role", ctx.Request())
		}
	}

	if input.Permissions != nil {
		if err := app.models.Permissions.ReplaceManyForRole(role.ID, selectedPermissionIDs); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchRoleHandler] failed to replace permissions", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Role updated successfully"})
}

// dashboardDeleteRoleHandler godoc
// @Summary     Delete role
// @Description Soft delete role by ID
// @Tags        Roles
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Role ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles/{id} [delete]
func (app *application) dashboardDeleteRoleHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid role id")
	}

	err = app.models.Roles.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		case errors.Is(err, data.ErrNotPermittedToUpdate):
			return app.ErrForbidden(err.Error())
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteRoleHandler] failed to remove role", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Role removed successfully"})
}

// dashboardRestoreRoleHandler godoc
// @Summary     Restore role
// @Description Restore inactive role by ID
// @Tags        Roles
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Role ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/roles/{id}/restore [patch]
func (app *application) dashboardRestoreRoleHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid role id")
	}

	role, err := app.models.Roles.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreRoleHandler] failed to get role", ctx.Request())
		}
	}

	if role.IsActive {
		return app.ErrFailedValidation(envelope{"role": "role is already active"})
	}

	err = app.models.Roles.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"role": "role is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreRoleHandler] failed to restore role", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Role restored successfully"})
}

func (app *application) resolveRolePermissions(requestedCodes []string, allPermissions []*data.Permission) ([]*data.Permission, error) {
	if len(requestedCodes) == 0 {
		return allPermissions, nil
	}

	permissionByCode := make(map[string]*data.Permission, len(allPermissions))
	for _, permission := range allPermissions {
		permissionByCode[strings.ToLower(string(permission.Code))] = permission
	}

	selected := make([]*data.Permission, 0, len(requestedCodes))
	seen := make(map[string]struct{}, len(requestedCodes))

	for _, rawCode := range requestedCodes {
		code := strings.ToLower(strings.TrimSpace(rawCode))
		if code == "" {
			return nil, app.ErrFailedValidation(envelope{"permissions": "permission code cannot be empty"})
		}

		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}

		permission, ok := permissionByCode[code]
		if !ok {
			return nil, app.ErrFailedValidation(envelope{"permissions": "one or more permissions not found"})
		}

		selected = append(selected, permission)
	}

	return selected, nil
}

func (app *application) permissionIDsFromPermissions(permissions []*data.Permission) []int64 {
	permissionIDs := make([]int64, len(permissions))
	for i, permission := range permissions {
		permissionIDs[i] = permission.ID
	}

	return permissionIDs
}
