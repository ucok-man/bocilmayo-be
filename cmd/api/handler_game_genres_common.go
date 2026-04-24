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

// commonGetManyGameGenresHandler godoc
// @Summary     Get many game genres
// @Description List game genres with filter and pagination
// @Tags        Game Genres
// @Produce     json
// @Success     200 {object} swaggerGameGenresResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /game-genres [get]
// @Router      /dashboard/game-genres [get]
func (app *application) commonGetManyGameGenresHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllGameGenresQueryDTO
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

	genres, err := app.models.GameGenres.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[commonGetManyGameGenresHandler] failed to get game genres", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"game_genres": genres})
}

// commonGetOneGameGenreHandler godoc
// @Summary     Get one game genre
// @Description Get game genre detail by ID
// @Tags        Game Genres
// @Produce     json
// @Param       id path int true "Game Genre ID"
// @Success     200 {object} swaggerGameGenreResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /game-genres/{id} [get]
// @Router      /dashboard/game-genres/{id} [get]
func (app *application) commonGetOneGameGenreHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game genre id")
	}

	genre, err := app.models.GameGenres.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneGameGenreHandler] failed to get game genre", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"game_genre": genre})
}
