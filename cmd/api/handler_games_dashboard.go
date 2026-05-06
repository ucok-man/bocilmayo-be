package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

// dashboardCreateGameHandler godoc
// @Summary     Create game
// @Description Create a new game with categories, genres, and target fields
// @Tags        Games
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateGameDTO true "Create game payload"
// @Success     201 {object} swaggerGameResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/games [post]
func (app *application) dashboardCreateGameHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateGameDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if err := app.validateGameCategoryIDs(input.GameCategoryIDs, ctx); err != nil {
		return err
	}

	if err := app.validateGameGenreIDs(input.GameGenreIDs, ctx); err != nil {
		return err
	}

	if err := app.validateDashboardTargetFields(input.TargetFields); err != nil {
		return err
	}

	if err := app.validateDashboardCrossTargetFields(input.TargetFields, input.CrossTargetFields); err != nil {
		return err
	}

	// Build target fields
	targetFields := app.buildDataTargetFields(input.TargetFields)
	crossTargetFields := app.buildDataCrossTargetFields(input.CrossTargetFields)

	slug := utility.Slugify(input.Name)

	game := &data.Game{
		Name:              input.Name,
		Slug:              slug,
		Provider:          input.Provider,
		Description:       input.Description,
		ImageLogo:         input.ImageLogo,
		ImageBackground:   input.ImageBackground,
		TargetFields:      targetFields,
		CrossTargetFields: crossTargetFields,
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
	if err := app.models.GameCategories.AssignManyForGame(game.ID, input.GameCategoryIDs); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign categories", ctx.Request())
	}

	// Assign genres
	if err := app.models.GameGenres.AssignManyForGame(game.ID, input.GameGenreIDs); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateGameHandler] failed to assign genres", ctx.Request())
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

// dashboardPatchGameHandler godoc
// @Summary     Update game
// @Description Update game fields, categories, genres, and target fields
// @Tags        Games
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game ID"
// @Param       body body dto.DashboardPatchGameDTO true "Patch game payload"
// @Success     200 {object} swaggerGameResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure     409 {object} swaggerErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/games/{id} [patch]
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

	if input.Name == nil && input.Provider == nil && input.Description == nil && input.ImageLogo == nil && input.ImageBackground == nil && input.TargetFields == nil && input.CrossTargetFields == nil && input.GameCategoryIDs == nil && input.GameGenreIDs == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.GameCategoryIDs != nil {
		if err := app.validateGameCategoryIDs(*input.GameCategoryIDs, ctx); err != nil {
			return err
		}
	}

	if input.GameGenreIDs != nil {
		if err := app.validateGameGenreIDs(*input.GameGenreIDs, ctx); err != nil {
			return err
		}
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
		if err := app.validateDashboardTargetFields(*input.TargetFields); err != nil {
			return err
		}

		targetFields := app.buildDataTargetFields(*input.TargetFields)
		game.TargetFields = targetFields
	}

	if input.CrossTargetFields != nil {
		targetFieldsForValidation := make([]dto.TargetFieldDTO, len(game.TargetFields))
		for i, targetField := range game.TargetFields {
			targetFieldsForValidation[i] = dto.TargetFieldDTO{ID: targetField.ID}
		}

		if err := app.validateDashboardCrossTargetFields(targetFieldsForValidation, *input.CrossTargetFields); err != nil {
			return err
		}

		crossTargetFields := app.buildDataCrossTargetFields(*input.CrossTargetFields)
		game.CrossTargetFields = crossTargetFields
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
		if err := app.models.GameCategories.ReplaceManyForGame(game.ID, *input.GameCategoryIDs); err != nil {
			return app.ErrInternalServer(err, "[dashboardPatchGameHandler] failed to replace categories", ctx.Request())
		}
	}

	if input.GameGenreIDs != nil {
		if err := app.models.GameGenres.ReplaceManyForGame(game.ID, *input.GameGenreIDs); err != nil {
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

// dashboardDeleteGameHandler godoc
// @Summary     Delete game
// @Description Soft delete game by ID
// @Tags        Games
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/games/{id} [delete]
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

// dashboardRestoreGameHandler godoc
// @Summary     Restore game
// @Description Restore inactive game by ID
// @Tags        Games
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Game ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/games/{id}/restore [patch]
func (app *application) dashboardRestoreGameHandler(ctx *echo.Context) error {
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
			return app.ErrInternalServer(err, "[dashboardRestoreGameHandler] failed to get game", ctx.Request())
		}
	}

	if game.IsActive {
		return app.ErrFailedValidation(envelope{"game": "game is already active"})
	}

	err = app.models.Games.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"game": "game is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreGameHandler] failed to restore game", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Game restored successfully"})
}

func (app *application) validateGameCategoryIDs(categoryIDs []int64, ctx *echo.Context) error {
	if len(categoryIDs) == 0 {
		return nil
	}

	seen := make(map[int64]struct{}, len(categoryIDs))
	for _, categoryID := range categoryIDs {
		if categoryID < 1 {
			return app.ErrFailedValidation(envelope{"game_category_ids": "must contain positive ids"})
		}

		if _, ok := seen[categoryID]; ok {
			continue
		}
		seen[categoryID] = struct{}{}

		_, err := app.models.GameCategories.GetOneByID(categoryID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"game_category_ids": fmt.Sprintf("not found game category id %d", categoryID)})
			default:
				return app.ErrInternalServer(err, "[validateGameCategoryIDs] failed to validate game categories", ctx.Request())
			}
		}
	}

	return nil
}

func (app *application) validateGameGenreIDs(genreIDs []int64, ctx *echo.Context) error {
	if len(genreIDs) == 0 {
		return nil
	}

	seen := make(map[int64]struct{}, len(genreIDs))
	for _, genreID := range genreIDs {
		if genreID < 1 {
			return app.ErrFailedValidation(envelope{"game_genre_ids": "must contain positive ids"})
		}

		if _, ok := seen[genreID]; ok {
			continue
		}
		seen[genreID] = struct{}{}

		_, err := app.models.GameGenres.GetOneByID(genreID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"game_genre_ids": fmt.Sprintf("not found game genre id %d", genreID)})
			default:
				return app.ErrInternalServer(err, "[validateGameGenreIDs] failed to validate game genres", ctx.Request())
			}
		}
	}

	return nil
}

func (app *application) validateDashboardTargetFields(targetFields []dto.TargetFieldDTO) error {
	if len(targetFields) == 0 {
		return app.ErrFailedValidation(envelope{"target_fields": "at least one target field is required"})
	}

	seenIDs := make(map[string]struct{}, len(targetFields))

	for i, tf := range targetFields {
		fieldPrefix := fmt.Sprintf("target_fields[%d]", i)

		if tf.ID != "" {
			if _, ok := seenIDs[tf.ID]; ok {
				return app.ErrFailedValidation(envelope{"target_fields": fmt.Sprintf("%s.id must be unique", fieldPrefix)})
			}
			seenIDs[tf.ID] = struct{}{}
		}

		switch data.TargetFieldType(tf.Type) {
		case data.TargetFieldTypeInput:
			if len(tf.Validations) == 0 {
				return app.ErrFailedValidation(envelope{"target_fields": fmt.Sprintf("%s.validations is required for input type", fieldPrefix)})
			}
			if len(tf.SelectOptions) > 0 {
				return app.ErrFailedValidation(envelope{"target_fields": fmt.Sprintf("%s.select_options must be empty for input type", fieldPrefix)})
			}
		case data.TargetFieldTypeSelect:
			if len(tf.SelectOptions) == 0 {
				return app.ErrFailedValidation(envelope{"target_fields": fmt.Sprintf("%s.select_options is required for select type", fieldPrefix)})
			}
		}

		for _, validation := range tf.Validations {
			if _, ok := data.TargetFieldValidations[data.TargetFieldValidationKey(validation)]; !ok {
				return app.ErrFailedValidation(envelope{"target_fields": fmt.Sprintf("%s.validations contains an invalid validation key", fieldPrefix)})
			}
		}
	}

	return nil
}

func (app *application) validateDashboardCrossTargetFields(targetFields []dto.TargetFieldDTO, crossTargetFields []dto.CrossTargetFieldDTO) error {
	if len(crossTargetFields) == 0 {
		return nil
	}

	validTargetFieldIDs := make(map[string]struct{}, len(targetFields))
	for _, tf := range targetFields {
		if tf.ID != "" {
			validTargetFieldIDs[tf.ID] = struct{}{}
		}
	}

	seenIDs := make(map[string]struct{}, len(crossTargetFields))

	for i, cf := range crossTargetFields {
		fieldPrefix := fmt.Sprintf("cross_target_fields[%d]", i)

		if cf.ID != "" {
			if _, ok := seenIDs[cf.ID]; ok {
				return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.id must be unique", fieldPrefix)})
			}
			seenIDs[cf.ID] = struct{}{}
		}

		if strings.TrimSpace(cf.Validation) == "" {
			return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.validation is required", fieldPrefix)})
		}

		if _, ok := data.CrossTargetFieldValidations[data.CrossTargetFieldValidationKey(cf.Validation)]; !ok {
			return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.validation contains invalid validation key", fieldPrefix)})
		}

		if len(cf.TargetFieldIDs) != 2 {
			return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.target_field_id must contain 2 ids", fieldPrefix)})
		}

		seenTargetFieldIDs := make(map[string]struct{}, len(cf.TargetFieldIDs))
		for _, targetFieldID := range cf.TargetFieldIDs {
			if _, ok := validTargetFieldIDs[targetFieldID]; !ok {
				return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.target_field_id contains invalid id", fieldPrefix)})
			}
			if _, ok := seenTargetFieldIDs[targetFieldID]; ok {
				return app.ErrFailedValidation(envelope{"cross_target_fields": fmt.Sprintf("%s.target_field_id must be unique", fieldPrefix)})
			}
			seenTargetFieldIDs[targetFieldID] = struct{}{}
		}
	}

	return nil
}

func (app *application) buildDataTargetFields(inputTargetFields []dto.TargetFieldDTO) []*data.TargetField {
	targetFields := make([]*data.TargetField, len(inputTargetFields))

	for i, tf := range inputTargetFields {
		id := tf.ID
		if id == "" {
			id = uuid.New().String()
		}

		field := data.TargetField{
			ID:          id,
			Type:        data.TargetFieldType(tf.Type),
			Label:       tf.Label,
			Instruction: tf.Instruction,
			Sparator:    tf.Sparator,
			UserValue:   tf.UserValue,
		}

		if len(tf.Validations) > 0 {
			field.Validations = make([]data.TargetFieldValidationKey, 0, len(tf.Validations))
			for _, validation := range tf.Validations {
				field.Validations = append(field.Validations, data.TargetFieldValidationKey(validation))
			}
		}

		for _, opt := range tf.SelectOptions {
			field.SelectOptions = append(field.SelectOptions, struct {
				Value string `json:"value"`
				Label string `json:"label"`
			}{Value: opt.Value, Label: opt.Label})
		}

		targetFields[i] = &field
	}

	return targetFields
}

func (app *application) buildDataCrossTargetFields(inputCrossTargetFields []dto.CrossTargetFieldDTO) []*data.CrossTargetField {
	if len(inputCrossTargetFields) == 0 {
		return nil
	}

	crossTargetFields := make([]*data.CrossTargetField, len(inputCrossTargetFields))

	for i, cf := range inputCrossTargetFields {
		id := cf.ID
		if id == "" {
			id = uuid.New().String()
		}

		crossTargetFields[i] = &data.CrossTargetField{
			ID:             id,
			Description:    cf.Description,
			Validation:     data.CrossTargetFieldValidationKey(cf.Validation),
			TargetFieldIds: cf.TargetFieldIDs,
			Values:         cf.Value,
		}
	}

	return crossTargetFields
}
