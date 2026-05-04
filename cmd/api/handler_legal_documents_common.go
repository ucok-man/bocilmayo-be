package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// commonGetLegalDocumentHandler godoc
// @Summary     Get legal document
// @Description Get legal document by slug
// @Tags        Legal Documents
// @Produce     json
// @Param       slug path string true "Legal document slug"
// @Success     200 {object} swaggerLegalDocumentResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /policies/{slug} [get]
func (app *application) commonGetLegalDocumentHandler(ctx *echo.Context) error {
	slug := strings.TrimSpace(ctx.Param("slug"))
	if _, ok := data.ResolveLegalDocumentTitle(slug); !ok {
		return app.ErrBadRequest("invalid policy slug")
	}

	document, err := app.models.LegalDocuments.GetOneBySlug(slug)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[commonGetLegalDocumentHandler] failed to get policy", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"document": document})
}
