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

// dashboardCreateFaqHandler godoc
// @Summary     Create FAQ
// @Description Create a new FAQ
// @Tags        FAQs
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateFAQDTO true "Create FAQ payload"
// @Success     201 {object} swaggerFaqResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faqs [post]
func (app *application) dashboardCreateFaqHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateFAQDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.CategoryID != nil {
		_, err := app.models.FAQCategories.GetOneByID(*input.CategoryID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"category_id": "faq category not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardCreateFaqHandler] failed to validate faq category", ctx.Request())
			}
		}
	}

	faq := &data.FAQ{
		Question:   strings.TrimSpace(input.Question),
		Answer:     strings.TrimSpace(input.Answer),
		SortOrder:  strings.TrimSpace(input.SortOrder),
		CategoryID: input.CategoryID,
		IsActive:   true,
	}

	if err := app.models.FAQs.InsertOne(faq); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateFaqHandler] failed to insert faq", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"faq": faq})
}

// dashboardPatchFaqHandler godoc
// @Summary     Update FAQ
// @Description Update FAQ by ID
// @Tags        FAQs
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ ID"
// @Param       body body dto.DashboardPatchFAQDTO true "Patch FAQ payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faqs/{id} [patch]
func (app *application) dashboardPatchFaqHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq id")
	}

	faq, err := app.models.FAQs.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchFaqHandler] failed to get faq", ctx.Request())
		}
	}

	var input dto.DashboardPatchFAQDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Question == nil &&
		input.Answer == nil &&
		input.SortOrder == nil &&
		input.CategoryID == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.CategoryID != nil {
		_, err := app.models.FAQCategories.GetOneByID(*input.CategoryID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"category_id": "faq category not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchFaqHandler] failed to validate faq category", ctx.Request())
			}
		}
	}

	if input.Question != nil {
		faq.Question = strings.TrimSpace(*input.Question)
	}
	if input.Answer != nil {
		faq.Answer = strings.TrimSpace(*input.Answer)
	}
	if input.SortOrder != nil {
		faq.SortOrder = strings.TrimSpace(*input.SortOrder)
	}
	if input.CategoryID != nil {
		faq.CategoryID = input.CategoryID
	}

	if err := app.models.FAQs.UpdateOne(faq); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrFailedValidation(envelope{"body": "faq was changed by another request, please refresh"})
		default:
			return app.ErrInternalServer(err, "[dashboardPatchFaqHandler] failed to patch faq", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "FAQ updated successfully"})
}

// dashboardDeleteFaqHandler godoc
// @Summary     Delete FAQ
// @Description Soft delete FAQ by ID
// @Tags        FAQs
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faqs/{id} [delete]
func (app *application) dashboardDeleteFaqHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq id")
	}

	err = app.models.FAQs.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteFaqHandler] failed to delete faq", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "FAQ removed successfully"})
}

// dashboardRestoreFaqHandler godoc
// @Summary     Restore FAQ
// @Description Restore inactive FAQ by ID
// @Tags        FAQs
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faqs/{id}/restore [patch]
func (app *application) dashboardRestoreFaqHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq id")
	}

	faq, err := app.models.FAQs.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreFaqHandler] failed to get faq", ctx.Request())
		}
	}

	if faq.IsActive {
		return app.ErrFailedValidation(envelope{"faq": "faq is already active"})
	}

	err = app.models.FAQs.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"faq": "faq is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreFaqHandler] failed to restore faq", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "FAQ restored successfully"})
}

// dashboardCreateFaqCategoryHandler godoc
// @Summary     Create FAQ category
// @Description Create a new FAQ category
// @Tags        FAQ Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.DashboardCreateFAQCategoryDTO true "Create FAQ category payload"
// @Success     201 {object} swaggerDataResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faq-categories [post]
func (app *application) dashboardCreateFaqCategoryHandler(ctx *echo.Context) error {
	var input dto.DashboardCreateFAQCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	category := &data.FAQCategory{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		SortOrder:   strings.TrimSpace(input.SortOrder),
		IsActive:    true,
	}

	if err := app.models.FAQCategories.InsertOne(category); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreateFaqCategoryHandler] failed to insert faq category", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"faq_category": category})
}

// dashboardPatchFaqCategoryHandler godoc
// @Summary     Update FAQ category
// @Description Update FAQ category by ID
// @Tags        FAQ Categories
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ Category ID"
// @Param       body body dto.DashboardPatchFAQCategoryDTO true "Patch FAQ category payload"
// @Success     200 {object} swaggerDataResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faq-categories/{id} [patch]
func (app *application) dashboardPatchFaqCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq category id")
	}

	category, err := app.models.FAQCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchFaqCategoryHandler] failed to get faq category", ctx.Request())
		}
	}

	var input dto.DashboardPatchFAQCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Description == nil && input.SortOrder == nil && input.IsActive == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.Name != nil {
		category.Name = strings.TrimSpace(*input.Name)
	}
	if input.Description != nil {
		category.Description = strings.TrimSpace(*input.Description)
	}
	if input.SortOrder != nil {
		category.SortOrder = strings.TrimSpace(*input.SortOrder)
	}
	if input.IsActive != nil {
		category.IsActive = *input.IsActive
	}

	if err := app.models.FAQCategories.UpdateOne(category); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchFaqCategoryHandler] failed to patch faq category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"faq_category": category})
}

// dashboardDeleteFaqCategoryHandler godoc
// @Summary     Delete FAQ category
// @Description Soft delete FAQ category by ID
// @Tags        FAQ Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faq-categories/{id} [delete]
func (app *application) dashboardDeleteFaqCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq category id")
	}

	err = app.models.FAQCategories.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeleteFaqCategoryHandler] failed to delete faq category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "FAQ category removed successfully"})
}

// dashboardRestoreFaqCategoryHandler godoc
// @Summary     Restore FAQ category
// @Description Restore inactive FAQ category by ID
// @Tags        FAQ Categories
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "FAQ Category ID"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/faq-categories/{id}/restore [patch]
func (app *application) dashboardRestoreFaqCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid faq category id")
	}

	category, err := app.models.FAQCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreFaqCategoryHandler] failed to get faq category", ctx.Request())
		}
	}

	if category.IsActive {
		return app.ErrFailedValidation(envelope{"faq_category": "faq category is already active"})
	}

	err = app.models.FAQCategories.RestoreOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"faq_category": "faq category is already active"})
		default:
			return app.ErrInternalServer(err, "[dashboardRestoreFaqCategoryHandler] failed to restore faq category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "FAQ category restored successfully"})
}
