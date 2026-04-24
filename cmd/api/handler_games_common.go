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

// commonGetManyGamesHandler godoc
// @Summary     Get many games
// @Description List games with filter and pagination
// @Tags        Games
// @Produce     json
// @Success     200 {object} swaggerGamesResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /games [get]
// @Router      /dashboard/games [get]
func (app *application) commonGetManyGamesHandler(ctx *echo.Context) error {
	var input dto.CommonGetAllGamesQueryDTO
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
	if input.GameCategoryID != nil {
		filters = append(filters, data.Filter{
			Field:    "game_category_id",
			Operator: "=",
			Value:    *input.GameCategoryID,
		})
	}
	if input.GameGenreID != nil {
		filters = append(filters, data.Filter{
			Field:    "game_genre_id",
			Operator: "=",
			Value:    *input.GameGenreID,
		})
	}

	games, metadata, err := app.models.Games.GetMany(data.QueryOptions{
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

	for _, game := range games {
		game.GameCategories, err = app.models.GameCategories.GetManyForGame(game.ID)
		if err != nil {
			return app.ErrInternalServer(err, "[commonGetManyGamesHandler] failed to get game categories", ctx.Request())
		}

		game.GameGenres, err = app.models.GameGenres.GetManyForGame(game.ID)
		if err != nil {
			return app.ErrInternalServer(err, "[commonGetManyGamesHandler] failed to get game genres", ctx.Request())
		}
	}

	if err != nil {
		return app.ErrInternalServer(err, "[commonGetManyGamesHandler] failed to get games", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{
		"games":    games,
		"metadata": metadata,
	})
}

// commonGetOneGameHandler godoc
// @Summary     Get one game
// @Description Get game detail by ID
// @Tags        Games
// @Produce     json
// @Param       id path int true "Game ID"
// @Success     200 {object} swaggerGameResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /games/{id} [get]
// @Router      /dashboard/games/{id} [get]
func (app *application) commonGetOneGameHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game id")
	}

	game, err := app.models.Games.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetOneGameHandler] failed to get game", ctx.Request())
		}
	}

	game.GameCategories, err = app.models.GameCategories.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[commonGetOneGameHandler] failed to get game categories", ctx.Request())
	}

	game.GameGenres, err = app.models.GameGenres.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[commonGetOneGameHandler] failed to get game genres", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"game": game})
}
