package main

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
)

func (app *application) commonUploadImageHandler(ctx *echo.Context) error {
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
		return app.ErrInternalServer(err, "[commonUploadImageHandler] failed to open uploaded file", ctx.Request())
	}
	defer src.Close()

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	url, err := app.storage.UploadImage(ctx.Request().Context(), filename, contentType, src)
	if err != nil {
		return app.ErrInternalServer(err, "[commonUploadImageHandler] failed to upload image", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"url": url})
}

func (app *application) commonRemoveImageHandler(ctx *echo.Context) error {
	var input dto.CommonRemoveGameImageDTO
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
		return app.ErrInternalServer(err, "[commonRemoveImageHandler] failed to delete image", ctx.Request())
	}

	return ctx.NoContent(http.StatusOK)
}
