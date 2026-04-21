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

func (app *application) dashboardCreatePaymentMethodHandler(ctx *echo.Context) error {
	var input dto.DashboardCreatePaymentMethodDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	_, err := app.models.PaymentMethodCategories.GetOneByID(input.PaymentMethodCategoryID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{"payment_method_category_id": "payment method category not found"})
		default:
			return app.ErrInternalServer(err, "[dashboardCreatePaymentMethodHandler] failed to validate payment method category", ctx.Request())
		}
	}

	paymentMethod := &data.PaymentMethod{
		Name:                    input.Name,
		Image:                   input.Image,
		Provider:                data.PaymentMethodProvider(input.Provider),
		Code:                    input.Code,
		FeeFlat:                 input.FeeFlat,
		FeePercent:              input.FeePercent,
		PaymentMethodCategoryID: input.PaymentMethodCategoryID,
	}

	if err := app.models.PaymentMethods.InsertOne(paymentMethod); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreatePaymentMethodHandler] failed to insert payment method", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"payment_method": paymentMethod})
}

func (app *application) dashboardPatchPaymentMethodHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method id")
	}

	paymentMethod, err := app.models.PaymentMethods.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchPaymentMethodHandler] failed to get payment method", ctx.Request())
		}
	}

	var input dto.DashboardPatchPaymentMethodDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	if input.Name == nil && input.Image == nil && input.Provider == nil && input.Code == nil &&
		input.FeeFlat == nil && input.FeePercent == nil && input.PaymentMethodCategoryID == nil && input.IsActive == nil {
		return app.ErrFailedValidation(envelope{"body": "at least one field must be provided"})
	}

	if input.PaymentMethodCategoryID != nil {
		_, err := app.models.PaymentMethodCategories.GetOneByID(*input.PaymentMethodCategoryID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{"payment_method_category_id": "payment method category not found"})
			default:
				return app.ErrInternalServer(err, "[dashboardPatchPaymentMethodHandler] failed to validate payment method category", ctx.Request())
			}
		}
	}

	if input.Name != nil {
		paymentMethod.Name = *input.Name
	}
	if input.Image != nil {
		paymentMethod.Image = *input.Image
	}
	if input.Provider != nil {
		paymentMethod.Provider = data.PaymentMethodProvider(*input.Provider)
	}
	if input.Code != nil {
		paymentMethod.Code = *input.Code
	}
	if input.FeeFlat != nil {
		paymentMethod.FeeFlat = *input.FeeFlat
	}
	if input.FeePercent != nil {
		paymentMethod.FeePercent = *input.FeePercent
	}
	if input.PaymentMethodCategoryID != nil {
		paymentMethod.PaymentMethodCategoryID = *input.PaymentMethodCategoryID
	}
	if input.IsActive != nil {
		paymentMethod.IsActive = *input.IsActive
	}

	if err := app.models.PaymentMethods.UpdateOne(paymentMethod); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchPaymentMethodHandler] failed to update payment method", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Payment method updated successfully"})
}

func (app *application) dashboardDeletePaymentMethodHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method id")
	}

	err = app.models.PaymentMethods.DeleteOneSoft(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeletePaymentMethodHandler] failed to remove payment method", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Payment method removed successfully"})
}

func (app *application) dashboardCreatePaymentMethodCategoryHandler(ctx *echo.Context) error {
	var input dto.DashboardCreatePaymentMethodCategoryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	category := &data.PaymentMethodCategory{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		SortOrder:   input.SortOrder,
	}

	if err := app.models.PaymentMethodCategories.InsertOne(category); err != nil {
		return app.ErrInternalServer(err, "[dashboardCreatePaymentMethodCategoryHandler] failed to insert payment method category", ctx.Request())
	}

	return ctx.JSON(http.StatusCreated, envelope{"payment_method_category": category})
}

func (app *application) dashboardPatchPaymentMethodCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method category id")
	}

	category, err := app.models.PaymentMethodCategories.GetOneByID(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchPaymentMethodCategoryHandler] failed to get payment method category", ctx.Request())
		}
	}

	var input dto.DashboardPatchPaymentMethodCategoryDTO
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
		category.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		category.IsActive = *input.IsActive
	}

	if err := app.models.PaymentMethodCategories.UpdateOne(category); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			return app.ErrEditConflict()
		default:
			return app.ErrInternalServer(err, "[dashboardPatchPaymentMethodCategoryHandler] failed to update payment method category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"payment_method_category": category})
}

func (app *application) dashboardDeletePaymentMethodCategoryHandler(ctx *echo.Context) error {
	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid payment method category id")
	}

	if err := app.models.PaymentMethodCategories.DeleteOneSoft(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[dashboardDeletePaymentMethodCategoryHandler] failed to remove payment method category", ctx.Request())
		}
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Payment method category removed successfully"})
}
