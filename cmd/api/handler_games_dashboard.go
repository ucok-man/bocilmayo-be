package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

func (app *application) dashboardCreateGameHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateGameDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	// Build target fields
	targetFields := make([]data.TargetField, len(input.TargetFields))
	for i, tf := range input.TargetFields {
		field := data.TargetField{
			Type:        data.TargetFieldType(tf.Type),
			Key:         tf.Key,
			Label:       tf.Label,
			Instruction: tf.Instruction,
		}
		for _, v := range tf.Validations {
			field.Validations = append(field.Validations, data.TargetFieldValidation(v))
		}
		for _, opt := range tf.SelectOptions {
			field.SelectOptions = append(field.SelectOptions, struct {
				Value string `json:"value"`
				Label string `json:"label"`
			}{Value: opt.Value, Label: opt.Label})
		}
		targetFields[i] = field
	}

	slug := utility.Slugify(input.Name)

	game := &data.Game{
		Name:            input.Name,
		Slug:            slug,
		Provider:        input.Provider,
		Description:     input.Description,
		ImageLogo:       input.ImageLogo,
		ImageBackground: input.ImageBackground,
		TargetFields:    targetFields,
	}

	if err := app.models.Games.InsertOne(game); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateGameSlug):
			return app.ErrDuplicateGameSlug()
		default:
			return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to insert game", ctx.Request())
		}
	}

	// Assign categories
	if len(input.GameCategoryIDs) > 0 {
		// Validate all category IDs exist
		for _, id := range input.GameCategoryIDs {
			_, err := app.models.GameCategories.GetOneByID(id)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrFailedValidation(envelope{"game_category_ids": "one or more game categories not found"})
				default:
					return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to validate game categories", ctx.Request())
				}
			}
		}
		categories := make([]*data.GameCategory, len(input.GameCategoryIDs))
		for i, id := range input.GameCategoryIDs {
			categories[i] = &data.GameCategory{ID: id}
		}
		if err := app.models.GameCategories.AssignManyForGame(game.ID, categories); err != nil {
			return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign categories", ctx.Request())
		}
	}

	// Assign genres
	if len(input.GameGenreIDs) > 0 {
		// Validate all genre IDs exist
		for _, id := range input.GameGenreIDs {
			_, err := app.models.GameGenres.GetOneByID(id)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrFailedValidation(envelope{"game_genre_ids": "one or more game genres not found"})
				default:
					return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to validate game genres", ctx.Request())
				}
			}
		}
		genres := make([]*data.GameGenre, len(input.GameGenreIDs))
		for i, id := range input.GameGenreIDs {
			genres[i] = &data.GameGenre{ID: id}
		}
		if err := app.models.GameGenres.AssignManyForGame(game.ID, genres); err != nil {
			return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign genres", ctx.Request())
		}
	}

	var err error
	game.GameCategories, err = app.models.GameCategories.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to load categories", ctx.Request())
	}

	game.GameGenres, err = app.models.GameGenres.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to load genres", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"game": game})
}

func (app *application) dashboardPatchGameHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game id")
	}

	var input dto.DashboardPatchGameDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Provider == nil && input.Description == nil && input.ImageLogo == nil && input.ImageBackground == nil && input.TargetFields == nil && input.GameCategoryIDs == nil && input.GameGenreIDs == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	game, err := app.models.Games.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to get game", ctx.Request())
		}
	}

	if input.Name != nil {
		game.Name = *input.Name
		game.Slug = utility.Slugify(*input.Name)
	}
	if input.Provider != nil {
		game.Provider = *input.Provider
	}
	if input.Description != nil {
		game.Description = *input.Description
	}
	if input.ImageLogo != nil {
		game.ImageLogo = *input.ImageLogo
	}
	if input.ImageBackground != nil {
		game.ImageBackground = *input.ImageBackground
	}
	if input.TargetFields != nil {
		targetFields := make([]data.TargetField, len(*input.TargetFields))
		for i, tf := range *input.TargetFields {
			field := data.TargetField{
				Type:        data.TargetFieldType(tf.Type),
				Key:         tf.Key,
				Label:       tf.Label,
				Instruction: tf.Instruction,
			}
			for _, v := range tf.Validations {
				field.Validations = append(field.Validations, data.TargetFieldValidation(v))
			}
			for _, opt := range tf.SelectOptions {
				field.SelectOptions = append(field.SelectOptions, struct {
					Value string `json:"value"`
					Label string `json:"label"`
				}{Value: opt.Value, Label: opt.Label})
			}
			targetFields[i] = field
		}
		game.TargetFields = targetFields
	}

	if err := app.models.Games.UpdateOne(game); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateGameSlug):
			return app.ErrDuplicateGameSlug()
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to update game", ctx.Request())
		}
	}

	if input.GameCategoryIDs != nil {
		// Validate all category IDs exist
		for _, id := range *input.GameCategoryIDs {
			_, err := app.models.GameCategories.GetOneByID(id)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrFailedValidation(envelope{"game_category_ids": "one or more game categories not found"})
				default:
					return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to validate game categories", ctx.Request())
				}
			}
		}
		categories := make([]*data.GameCategory, len(*input.GameCategoryIDs))
		for i, categoryID := range *input.GameCategoryIDs {
			categories[i] = &data.GameCategory{ID: categoryID}
		}
		if err := app.models.GameCategories.ReplaceManyForGame(game.ID, categories); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to replace categories", ctx.Request())
		}
	}

	if input.GameGenreIDs != nil {
		// Validate all genre IDs exist
		for _, id := range *input.GameGenreIDs {
			_, err := app.models.GameGenres.GetOneByID(id)
			if err != nil {
				switch {
				case errors.Is(err, data.ErrRecordNotFound):
					return app.ErrFailedValidation(envelope{"game_genre_ids": "one or more game genres not found"})
				default:
					return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to validate game genres", ctx.Request())
				}
			}
		}
		genres := make([]*data.GameGenre, len(*input.GameGenreIDs))
		for i, genreID := range *input.GameGenreIDs {
			genres[i] = &data.GameGenre{ID: genreID}
		}
		if err := app.models.GameGenres.ReplaceManyForGame(game.ID, genres); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to replace genres", ctx.Request())
		}
	}

	game.GameCategories, err = app.models.GameCategories.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to load categories", ctx.Request())
	}

	game.GameGenres, err = app.models.GameGenres.GetManyForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to load genres", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"game": game})
}

func (app *application) dashboardDeleteGameHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid game id")
	}

	err = app.models.Games.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteGameHandler] failed to remove game", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game removed successfully"})
}
