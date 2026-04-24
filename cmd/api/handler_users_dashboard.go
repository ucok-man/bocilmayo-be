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

// dashboardCreateUserHandler godoc
// @Summary     Create user
// @Description Create a new user from dashboard
// @Tags        Users
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateUserDTO true "Create user payload"
// @Success     201 {object} swaggerUserResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/users [post]
func (app *application) dashboardCreateUserHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateUserDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	roleIDs, err := app.resolveUserRoles(input.Roles, ctx)
	if err != nil {
		return err
	}

	user := &data.User{
		Username:    input.Username,
		Image:       input.Image,
		PhoneNumber: input.PhoneNumber,
		CountryCode: input.CountryCode,
		Verified:    input.Verified != nil && *input.Verified,
	}

	if input.Balance != nil {
		user.Balance = *input.Balance
	}

	if err := user.SetPassword(input.Password); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateUserHandler] failed to hash password", ctx.Request())
	}

	if err := app.models.Users.InsertOne(user); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateUsername):
			return app.ErrDuplicateUsername()
		case errors.Is(err, data.ErrDuplicatePhoneNumber):
			return app.ErrDuplicatePhoneNumber()
		default:
			return app.ErrInternalServer(err, "[dashboardCreateUserHandler] failed to insert user", ctx.Request())
		}
	}

	if err := app.models.Roles.ReplaceManyForUser(user.ID, roleIDs); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"roles": "one or more roles not found"})
		default:
			return app.ErrInternalServer(err, "[dashboardCreateUserHandler] failed to assign roles", ctx.Request())
		}
	}

	user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateUserHandler] failed to load roles for user", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"user": user})
}

func (app *application) resolveUserRoles(requestedRoles []string, ctx *echo.Context) ([]int64, error) {
	roleIDs := make([]int64, 0, len(requestedRoles))
	seen := make(map[data.RoleType]struct{}, len(requestedRoles))

	for _, rawRole := range requestedRoles {
		roleName := data.RoleType(strings.ToLower(strings.TrimSpace(rawRole)))
		if roleName == "" {
			return nil, app.ErrFailedValidation(envelope{"roles": "role name cannot be empty"})
		}

		if _, exists := seen[roleName]; exists {
			continue
		}
		seen[roleName] = struct{}{}

		role, err := app.models.Roles.GetOneByName(roleName)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return nil, app.ErrFailedValidation(envelope{"roles": "one or more roles not found"})
			default:
				return nil, app.ErrInternalServer(err, "[resolveUserRoles] failed to validate roles", ctx.Request())
			}
		}

		roleIDs = append(roleIDs, role.ID)
	}

	return roleIDs, nil
}

// dashboardPatchUserHandler godoc
// @Summary     Update user
// @Description Update user data from dashboard
// @Tags        Users
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "User ID"
// @Param       body body dto.DashboardPatchUserDTO true "Patch user payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/users/{id} [patch]
func (app *application) dashboardPatchUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid user id")
	}

	user, err := app.models.Users.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to get user", ctx.Request())
		}
	}

	var input dto.DashboardPatchUserDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Username == nil && input.Image == nil && input.PhoneNumber == nil && input.CountryCode == nil && input.Password == nil && input.Roles == nil && input.Balance == nil && input.Verified == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	var roleIDs []int64
	if input.Roles != nil {
		roleIDs, err = app.resolveUserRoles(*input.Roles, ctx)
		if err != nil {
			return err
		}
	}

	if input.Username != nil {
		user.Username = *input.Username
	}
	if input.Image != nil {
		user.Image = *input.Image
	}
	if input.PhoneNumber != nil {
		user.PhoneNumber = *input.PhoneNumber
	}
	if input.CountryCode != nil {
		user.CountryCode = *input.CountryCode
	}
	if input.Verified != nil {
		user.Verified = *input.Verified
	}
	if input.Balance != nil {
		user.Balance = *input.Balance
	}

	if input.Password != nil {
		if err := user.SetPassword(*input.Password); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to hash password", ctx.Request())
		}
	}

	if input.Roles != nil {
		if err := app.models.Roles.ReplaceManyForUser(user.ID, roleIDs); err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"roles": "one or more roles not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to update roles", ctx.Request())
			}
		}
	}

	if err := app.models.Users.UpdateOne(user); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateUsername):
			return app.ErrDuplicateUsername()
		case errors.Is(err, data.ErrDuplicatePhoneNumber):
			return app.ErrDuplicatePhoneNumber()
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchUserHandler] failed to update user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User updated successfully"})
}

// dashboardDeleteUserHandler godoc
// @Summary     Delete user
// @Description Soft delete user by ID from dashboard
// @Tags        Users
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "User ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/users/{id} [delete]
func (app *application) dashboardDeleteUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid user id")
	}

	err = app.models.Users.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteUserHandler] failed to remove user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User removed successfully"})
}

// dashboardRestoreUserHandler godoc
// @Summary     Restore user
// @Description Restore inactive user account by ID from dashboard
// @Tags        Users
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "User ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/users/{id}/restore [patch]
func (app *application) dashboardRestoreUserHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid user id")
	}

	user, err := app.models.Users.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreUserHandler] failed to get user", ctx.Request())
		}
	}

	if user.IsActive {
		return app.ErrFailedValidation(envelope{"user": "user account is already active"})
	}

	err = app.models.Users.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"user": "user account is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreUserHandler] failed to restore user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "User restored successfully"})
}

// dashboardGetManyUsersHandler godoc
// @Summary     Get many users
// @Description List users with filter, search, sorting, and pagination
// @Tags        Users
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerUserResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/users [get]
func (app *application) dashboardGetManyUsersHandler(ctx *echo.Context) error {
	var input dto.DashboardGetManyUsersQueryDTO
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

	if input.Verified != nil {
		filters = append(filters, data.Filter{
			Field:    "verified",
			Operator: "=",
			Value:    *input.Verified,
		})
	}

	if input.Role != "" {
		filters = append(filters, data.Filter{
			Field:    "role",
			Operator: "=",
			Value:    input.Role,
		})
	}

	users, metadata, err := app.models.Users.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[dashboardGetManyUsersHandler] failed to get users", ctx.Request())
	}

	for _, user := range users {
		user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
		if err != nil {
			return app.ErrInternalServer(err, "[dashboardGetManyUsersHandler] failed to get roles for user", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{
		"users":    users,
		"metadata": metadata,
	})
}
