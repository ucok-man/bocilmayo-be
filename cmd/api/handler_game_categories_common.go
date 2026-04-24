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

// commonGetManyGameCategoriesHandler godoc
// @Summary     Get many game categories
// @Description List game categories with filter and pagination
// @Tags        Game Categories
// @Produce     json
// @Success     200 {object} swaggerGameCategoriesResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /game-categories [get]
// @Router      /dashboard/game-categories [get]
func (app *application) commonGetManyGameCategoriesHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllGameCategoriesQueryDTO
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

	categories, err := app.models.GameCategories.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyGameCategoriesHandler] failed to get game categories", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"game_categories": categories})
}

// commonGetOneGameCategoryHandler godoc
// @Summary     Get one game category
// @Description Get game category detail by ID
// @Tags        Game Categories
// @Produce     json
// @Param       id path int true "Game Category ID"
// @Success     200 {object} swaggerGameCategoryResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /game-categories/{id} [get]
// @Router      /dashboard/game-categories/{id} [get]
func (app *application) commonGetOneGameCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game category id")
	}

	category, err := app.models.GameCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneGameCategoryHandler] failed to get game category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"game_category": category})
}
