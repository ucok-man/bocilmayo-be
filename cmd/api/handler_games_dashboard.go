package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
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
		categories := make([]data.GameCategory, len(input.GameCategoryIDs))
		for i, id := range input.GameCategoryIDs {
			categories[i] = data.GameCategory{ID: id}
		}
		if err := app.models.GameCategories.AssignManyForGame(game.ID, categories); err != nil {
			return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign categories", ctx.Request())
		}
	}

	// Assign genres
	if len(input.GameGenreIDs) > 0 {
		genres := make([]data.GameGenre, len(input.GameGenreIDs))
		for i, id := range input.GameGenreIDs {
			genres[i] = data.GameGenre{ID: id}
		}
		if err := app.models.GameGenres.AssignManyForGame(game.ID, genres); err != nil {
			return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign genres", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusCreated, envelope{"game": game})
}

func (app *application) dashboardUploadGameImageHandler(ctx *echo.Context) error {
	file, err := ctx.FormFile("image")
	if err != nil {
		return app.ErrFailedValidation(envelope{"image": "image file is required"})
	}

	const maxSize = 5 << 20 // 5 MB
	if file.Size > maxSize {
		return app.ErrFailedValidation(envelope{"image": "image size must not exceed 5 MB"})
	}

	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}
	contentType, ok := allowedExts[ext]
	if !ok {
		return app.ErrFailedValidation(envelope{"image": "only .jpg, .jpeg, .png, and .webp images are allowed"})
	}

	src, err := file.Open()
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardUploadGameImageHandler] failed to open uploaded file", ctx.Request())
	}
	defer src.Close()

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	url, err := app.storage.UploadImage(ctx.Request().Context(), filename, contentType, src)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardUploadGameImageHandler] failed to upload image", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"url": url})
}

func (app *application) dashboardRemoveGameImageHandler(ctx *echo.Context) error {
	var input dto.DashboardRemoveGameImageDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}
	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	parsed, err := url.Parse(input.URL)
	if err != nil || parsed.Path == "" {
		return app.ErrFailedValidation(envelope{"url": "invalid image URL"})
	}

	// Path is like /images/uuid.jpg — strip leading slash to get the R2 key
	key := strings.TrimPrefix(parsed.Path, "/")
	if !strings.HasPrefix(key, "images/") {
		return app.ErrFailedValidation(envelope{"url": "URL does not point to a valid game image"})
	}

	if err := app.storage.Delete(ctx.Request().Context(), key); err != nil {
		return app.ErrInternalServer(err, "[dashboardRemoveGameImageHandler] failed to delete image", ctx.Request())
	}

	return ctx.NoContent(http.StatusOK)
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
		categories := make([]data.GameCategory, len(*input.GameCategoryIDs))
		for i, categoryID := range *input.GameCategoryIDs {
			categories[i] = data.GameCategory{ID: categoryID}
		}
		if err := app.models.GameCategories.ReplaceManyForGame(game.ID, categories); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to replace categories", ctx.Request())
		}
	}

	if input.GameGenreIDs != nil {
		genres := make([]data.GameGenre, len(*input.GameGenreIDs))
		for i, genreID := range *input.GameGenreIDs {
			genres[i] = data.GameGenre{ID: genreID}
		}
		if err := app.models.GameGenres.ReplaceManyForGame(game.ID, genres); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to replace genres", ctx.Request())
		}
	}

	game.GameCategories, err = app.models.GameCategories.GetAllForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to load categories", ctx.Request())
	}

	game.GameGenres, err = app.models.GameGenres.GetAllForGame(game.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to load genres", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"game": game})
}
