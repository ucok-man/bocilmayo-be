package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// dashboardUpsertLegalDocumentHandler godoc
// @Summary     Update legal document
// @Description Update legal document content by slug
// @Tags        Legal Documents
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       slug path string true "Legal document slug"
// @Param       body body dto.DashboardUpsertLegalDocumentDTO true "Update legal document payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/policies/{slug} [patch]
func (app *application) dashboardUpsertLegalDocumentHandler(ctx *echo.Context) error {
	slug := strings.TrimSpace(ctx.Param("slug"))
	title, ok := data.ResolveLegalDocumentTitle(slug)
	if !ok {
		return app.ErrBadRequest("invalid policy slug")
	}

	var input dto.DashboardUpsertLegalDocumentDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	document := &data.LegalDocument{
		Slug:    slug,
		Title:   title,
		Content: strings.TrimSpace(input.Content),
	}

	if err := app.models.LegalDocuments.UpsertOne(document); err != nil {
		return app.ErrInternalServer(err, "[dashboardUpsertLegalDocumentHandler] failed to upsert policy", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Policy updated successfully"})
}
