package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/duitku"
)

// frontCreateTopupHandler godoc
// @Summary     Create topup
// @Description Create a new balance topup transaction for authenticated user
// @Tags        Topups
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body dto.CreateTopupRequest true "Create topup payload"
// @Success     201 {object} swaggerTopupResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /topups [post]
func (app *application) frontCreateTopupHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)
	if user.IsAnonymous() {
		return app.ErrAuthenticationRequired()
	}

	var input dto.CreateTopupRequest
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	paymentMethod, err := app.models.PaymentMethods.GetOneByID(input.TopupPaymentMethod.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{
				"topup_payment_method.id": "payment method with the given id does not exist",
			})
		default:
			msg := app.stageTrack("frontCreateTopupHandler", strconv.FormatInt(user.ID, 10), "failed to get payment method by id")
			return app.ErrInternalServer(err, msg, ctx.Request())
		}
	}

	topup := &data.Topup{
		Invoice: app.generateOrderInvoiceCode(),
		Status:  data.TopupStatusPending,
		TopupAccount: &data.TopupAccount{
			Username:    user.Username,
			PhoneNumber: user.PhoneNumber,
			CountryCode: user.CountryCode,
			ReferenceID: user.ID,
		},
		TopupPaymentMethod: &data.TopupPaymentMethod{
			Name:        paymentMethod.Name,
			Provider:    paymentMethod.Provider,
			Code:        paymentMethod.Code,
			FeeFlat:     paymentMethod.FeeFlat,
			FeePercent:  paymentMethod.FeePercent,
			ReferenceID: paymentMethod.ID,
		},
	}

	feeAmount := app.calculateTopupFee(input.Amount, topup.TopupPaymentMethod)
	topup.TopupPayment = &data.TopupPayment{
		BaseAmount:           input.Amount,
		FeeAmount:            feeAmount,
		DeprecatedUniqAmount: 0,
		TotalAmount:          input.Amount + feeAmount,
	}

	topup.Logs = append(topup.Logs, fmt.Sprintf("[Stage] Topup initialization complete invoice=%s status=%s", topup.Invoice, topup.Status))

	if err := app.createTopupPaymentData(ctx, user, topup); err != nil {
		return err
	}

	if err := app.models.Topups.InsertOne(topup); err != nil {
		return app.ErrInternalServer(err, "[frontCreateTopupHandler] failed to insert topup to database", ctx.Request())
	}

	shouldNotify := topup.TopupAccount != nil
	var message string
	if shouldNotify {
		paymentExpiryAt := topup.CreatedAt.Add(time.Duration(app.config.Duitku.ExpiryPeriod) * time.Minute)
		message, err = app.renderMessageTemplate("user-topup-new.tmpl", envelope{
			"Invoice":            topup.Invoice,
			"CreatedAt":          topup.CreatedAt,
			"Status":             topup.Status,
			"TopupAccount":       topup.TopupAccount,
			"TopupPaymentMethod": topup.TopupPaymentMethod,
			"TopupPayment":       topup.TopupPayment,
			"PaymentExpiryAt":    paymentExpiryAt,
		})
		if err != nil {
			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "frontCreateTopupHandler", fmt.Sprintf("[ERROR] Failed to render topup new template: %v", err))

			app.logError(1, app.stageTrack("frontCreateTopupHandler", topup.Invoice, "failed to render topup new template"), slog.Any("error", err))
			shouldNotify = false
		}
	}

	if shouldNotify {
		app.background(func() {
			res, err := app.fonnte.SendTextMessage(topup.TopupAccount.PhoneNumber, message, topup.TopupAccount.CountryCode)
			if err != nil {
				app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "frontCreateTopupHandler", fmt.Sprintf("[ERROR] Failed to send topup new message: %v", err))

				app.logError(1, app.stageTrack("frontCreateTopupHandler", topup.Invoice, "failed to send topup new message"), slog.Any("error", err), slog.Any("response", res))
				return
			}

			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "frontCreateTopupHandler", "[Success] Topup new message sent to user")
		})
	}

	if topup.TopupPayment != nil {
		topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
	}

	return ctx.JSON(http.StatusCreated, envelope{
		"topup": topup,
	})
}

// frontGetOneOwnIdTopupHandler godoc
// @Summary     Get own topup by ID
// @Description Get authenticated user topup detail by numeric ID
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Topup ID"
// @Success     200 {object} swaggerTopupResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /topups/{id} [get]
func (app *application) frontGetOneOwnIdTopupHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)

	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid topup id")
	}

	topup, err := app.models.Topups.GetOneOwnByID(id, user.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[frontGetOneOwnIdTopupHandler] failed to get topup by id", ctx.Request())
		}
	}

	if topup.TopupAccount == nil || topup.TopupAccount.ReferenceID != user.ID {
		return app.ErrNotFoundRecord()
	}

	if topup.TopupPayment != nil {
		topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
	}

	return ctx.JSON(http.StatusOK, envelope{
		"topup": topup,
	})
}

// frontGetAllOwnTopupsHandler godoc
// @Summary     Get own topups
// @Description List authenticated user topups with filter and pagination
// @Tags        Topups
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerTopupsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /topups [get]
func (app *application) frontGetAllOwnTopupsHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)
	if user.IsAnonymous() {
		return app.ErrAuthenticationRequired()
	}

	var input dto.FrontGetAllTopupsQueryDTO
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

	filters := []data.Filter{
		{
			Field:    "user_id",
			Operator: "=",
			Value:    user.ID,
		},
	}
	if input.IsActive != nil {
		filters = append(filters, data.Filter{
			Field:    "is_active",
			Operator: "=",
			Value:    *input.IsActive,
		})
	}
	if input.Status != "" {
		filters = append(filters, data.Filter{
			Field:    "status",
			Operator: "=",
			Value:    data.TopupStatus(input.Status),
		})
	}
	if input.Provider != "" {
		filters = append(filters, data.Filter{
			Field:    "provider",
			Operator: "=",
			Value:    input.Provider,
		})
	}

	topups, metadata, err := app.models.Topups.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[frontGetAllOwnTopupsHandler] failed to get topups", ctx.Request())
	}

	for _, topup := range topups {
		if topup != nil && topup.TopupPayment != nil {
			topup.TopupPayment.PaymentData = app.sanitizePaymentDataForResponse(topup.TopupPayment.PaymentData)
		}
	}

	return ctx.JSON(http.StatusOK, envelope{
		"topups":   topups,
		"metadata": metadata,
	})
}

func (app *application) calculateTopupFee(baseAmount int, paymentMethod *data.TopupPaymentMethod) int {
	if paymentMethod == nil {
		return 0
	}
	if paymentMethod.FeePercent != 0 {
		return int(float64(baseAmount) * (paymentMethod.FeePercent / 100))
	}
	if paymentMethod.FeeFlat != 0 {
		return paymentMethod.FeeFlat
	}
	return 0
}

func (app *application) createTopupPaymentData(ctx *echo.Context, user *data.User, topup *data.Topup) error {
	pd := &data.PaymentData{
		MerchantOrderID:   topup.Invoice,
		PaymentMethodCode: topup.TopupPaymentMethod.Code,
		PaymentMethodID:   topup.TopupPaymentMethod.ReferenceID,
		Channel:           topup.TopupPaymentMethod.Name,
	}

	switch topup.TopupPaymentMethod.Provider {
	case data.PaymentMethodProviderDuitku:
		itemDetails := []duitku.ItemDetail{
			{
				Name:     "Balance Topup",
				Price:    topup.TopupPayment.BaseAmount,
				Quantity: 1,
			},
		}
		if topup.TopupPayment.FeeAmount > 0 {
			itemDetails = append(itemDetails, duitku.ItemDetail{
				Name:     "Payment Fee",
				Price:    topup.TopupPayment.FeeAmount,
				Quantity: 1,
			})
		}

		email := "customer@bocilmayo.local"
		if strings.TrimSpace(user.Username) != "" {
			email = fmt.Sprintf("%s@bocilmayo.local", strings.ToLower(strings.TrimSpace(user.Username)))
		}

		duitkuResponse, err := app.duitku.CreateTransaction(ctx.Request().Context(), duitku.CreateTransactionRequest{
			PaymentAmount:   topup.TopupPayment.TotalAmount,
			PaymentMethod:   topup.TopupPaymentMethod.Code,
			MerchantOrderID: topup.Invoice,
			ProductDetails:  "Topup Balance",
			Email:           email,
			CustomerVAName:  app.buildCustomerVAName(&data.OrderAccount{Username: user.Username, PhoneNumber: user.PhoneNumber}),
			PhoneNumber:     strings.TrimSpace(user.PhoneNumber),
			CallbackURL:     app.config.Duitku.TopupCallbackURL,
			ReturnURL:       app.config.Duitku.TopupReturnURL,
			ExpiryPeriod:    app.config.Duitku.ExpiryPeriod,
			ItemDetails:     itemDetails,
		})
		if err != nil {
			return app.ErrInternalServer(err, "[createTopupPaymentData] failed to create duitku transaction", ctx.Request())
		}

		amount, err := strconv.ParseInt(duitkuResponse.Amount, 10, 64)
		if err != nil {
			return app.ErrInternalServer(fmt.Errorf("invalid payment amount format in duitku response: %w", err), "[createTopupPaymentData] invalid duitku response", ctx.Request())
		}

		pd.Data = &data.PaymentDetail{
			Provider:      string(topup.TopupPaymentMethod.Provider),
			MerchantCode:  app.config.Duitku.MerchantCode,
			Reference:     duitkuResponse.Reference,
			PaymentURL:    duitkuResponse.PaymentURL,
			VANumber:      duitkuResponse.VANumber,
			QRString:      duitkuResponse.QRString,
			AppURL:        duitkuResponse.AppURL,
			StatusMessage: duitkuResponse.StatusMessage,
			Amount:        amount,
			StatusCode:    duitkuResponse.StatusCode,
		}

	case data.PaymentMethodProviderManual:
		pd.Data = &data.PaymentDetail{
			Provider:      string(data.PaymentMethodProviderManual),
			Amount:        int64(topup.TopupPayment.TotalAmount),
			StatusMessage: "MANUAL_CHECK",
			StatusCode:    "MANUAL_PENDING",
		}

	default:
		pd.Data = &data.PaymentDetail{
			Provider:      string(topup.TopupPaymentMethod.Provider),
			Amount:        int64(topup.TopupPayment.TotalAmount),
			StatusMessage: "MANUAL_CHECK",
			StatusCode:    "MANUAL_PENDING",
		}
	}

	topup.TopupPayment.PaymentData = pd
	return nil
}
