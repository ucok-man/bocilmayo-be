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
)

// frontGetAllOwnOrderHandler godoc
// @Summary     Get own orders
// @Description List authenticated user orders
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerOrdersResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /orders [get]
func (app *application) frontGetAllOwnOrderHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)
	if user.IsAnonymous() {
		return app.ErrAuthenticationRequired()
	}

	var input dto.FrontGetAllOwnOrdersQueryDTO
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
	filters = append(filters, data.Filter{
		Field:    "user_id",
		Operator: "=",
		Value:    user.ID,
	})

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
			Value:    data.OrderStatus(input.Status),
		})
	}
	if input.Provider != "" {
		filters = append(filters, data.Filter{
			Field:    "provider",
			Operator: "=",
			Value:    input.Provider,
		})
	}

	orders, metadata, err := app.models.Orders.GetMany(data.QueryOptions{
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
		return app.ErrInternalServer(err, "[frontGetAllOwnOrderHandler] failed to get orders", ctx.Request())
	}

	for _, order := range orders {
		if order != nil && order.OrderPayment != nil {
			order.OrderPayment.PaymentData = app.sanitizePaymentDataForResponse(order.OrderPayment.PaymentData)
		}
	}

	return ctx.JSON(http.StatusOK, envelope{
		"orders":   orders,
		"metadata": metadata,
	})
}

// frontGetOneOwnIdOrderHandler godoc
// @Summary     Get own order by ID
// @Description Get authenticated user order detail by numeric ID
// @Tags        Orders
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Order ID"
// @Success     200 {object} swaggerOrderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /orders/{id} [get]
func (app *application) frontGetOneOwnIdOrderHandler(ctx *echo.Context) error {
	user := app.contextGetUser(ctx)

	id, err := strconv.ParseInt(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id < 1 {
		return app.ErrBadRequest("invalid order id")
	}

	order, err := app.models.Orders.GetOneOwnByID(id, user.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[frontGetOneOwnIdOrderHandler] failed to get order by id", ctx.Request())
		}
	}

	order.OrderPayment.PaymentData = nil
	order.OrderProvider.Data = nil

	return ctx.JSON(http.StatusOK, envelope{
		"order": order,
	})
}

// frontGetOneInvoiceOrderHandler godoc
// @Summary     Get order by invoice
// @Description Get order detail by invoice code
// @Tags        Orders
// @Produce     json
// @Param       invoice path string true "Order invoice"
// @Success     200 {object} swaggerOrderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /orders/{invoice} [get]
func (app *application) frontGetOneInvoiceOrderHandler(ctx *echo.Context) error {
	invoice := strings.TrimSpace(ctx.Param("invoice"))
	if invoice == "" {
		return app.ErrBadRequest("invalid invoice")
	}

	order, err := app.models.Orders.GetOneByInvoice(invoice)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[frontGetOneInvoiceOrderHandler] failed to get order by invoice", ctx.Request())
		}
	}

	order.OrderPayment.PaymentData = nil
	order.OrderProvider.Data = nil

	return ctx.JSON(http.StatusOK, envelope{
		"order": order,
	})
}

// frontCreateOrderHandler godoc
// @Summary     Create order
// @Description Create a new order and initialize payment transaction
// @Tags        Orders
// @Accept      json
// @Produce     json
// @Param       body body dto.CreateOrderRequest true "Create order payload"
// @Success     201 {object} swaggerOrderResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /orders [post]
func (app *application) frontCreateOrderHandler(ctx *echo.Context) error {
	// Baca payload request dari client.
	var input dto.CreateOrderRequest
	if err := ctx.Bind(&input); err != nil {
		// Tolak request jika body tidak bisa diparse.
		return app.ErrBadRequest(err.Error())
	}

	// Jalankan validasi aturan DTO.
	if err := ctx.Validate(&input); err != nil {
		// Tolak request jika field wajib tidak valid.
		return app.ErrFailedValidation(err)
	}

	// validate phone wa number
	valid, err := app.fonnte.ValidatePhoneNumber(input.OrderAccount.PhoneNumber, input.OrderAccount.CountryCode)
	if err != nil {
		return app.ErrInternalServer(err, "[frontCreateOrderHandler] failed to validate phone number", ctx.Request())
	}
	if !valid {
		return app.ErrFailedValidation(envelope{
			"order_account.phone_number": "phone number is not valid wa number",
		})
	}

	// Siapkan aggregate order yang akan diisi bertahap.
	order := new(data.Order)

	// Resolve data account pelanggan.
	if err := app.resolveOrderAccount(order, input); err != nil {
		return err
	}

	// Resolve data produk yang dibeli.
	if err := app.resolveOrderProduct(order, input); err != nil {
		return err
	}

	// Resolve data game beserta target fields yang diisi user.
	if err := app.resolveOrderGame(order, input); err != nil {
		return err
	}

	// Resolve payment method dan snapshot metadata payment.
	if err := app.resolveOrderPaymentMethod(order, input); err != nil {
		return err
	}

	// Hitung nominal pembayaran dasar dan fee.
	baseAmount := order.OrderProduct.Price * order.OrderProduct.Quantity
	feeAmount := app.calculateOrderFee(baseAmount, order.OrderPaymentMethod)

	// Simpan ringkasan amount ke order payment.
	order.OrderPayment = &data.OrderPayment{
		BaseAmount:     baseAmount,
		FeeAmount:      feeAmount,
		TotalAmount:    baseAmount + feeAmount,
		DiscountAmount: 0,
	}

	// Set status awal order dan buat invoice.
	order.Status = data.OrderStatusPending
	order.Invoice = app.generateOrderInvoiceCode()

	log := fmt.Sprintf("[Stage] Order initialization complete invoice=%s status=%s", order.Invoice, order.Status)
	order.Logs = append(order.Logs, log)

	// Request payment transaction dan build data payment.
	if err := app.createOrderPaymentData(ctx, order); err != nil {
		return err
	}

	// Persist seluruh aggregate order.
	if err := app.models.Orders.InsertOne(order); err != nil {
		// Gagal simpan order adalah error internal.
		return app.ErrInternalServer(err, "[frontCreateOrderHandler] failed to insert order to database", ctx.Request())
	}

	app.logger.Info(app.stageTrack("frontCreateOrderHandler", order.Invoice, log))

	shouldNotify := order.OrderAccount != nil
	var message string
	if shouldNotify {
		paymentExpiryAt := order.CreatedAt.Add(time.Duration(app.config.Duitku.ExpiryPeriod) * time.Minute)
		message, err = app.renderMessageTemplate("user-order-new.tmpl", envelope{
			"Invoice":            order.Invoice,
			"CreatedAt":          order.CreatedAt,
			"Status":             order.Status,
			"OrderAccount":       order.OrderAccount,
			"OrderProduct":       order.OrderProduct,
			"OrderGame":          order.OrderGame,
			"OrderPaymentMethod": order.OrderPaymentMethod,
			"OrderPayment":       order.OrderPayment,
			"PaymentExpiryAt":    paymentExpiryAt,
		})
		if err != nil {
			app.appendOrderLogDBOnly(order.ID, order.Invoice, "frontCreateOrderHandler", fmt.Sprintf("[ERROR] Failed to render order new template: %v", err))
			app.logError(1, app.stageTrack("frontCreateOrderHandler", order.Invoice, "failed to render order new template"), slog.Any("error", err))
			shouldNotify = false
		}
	}

	if shouldNotify {
		app.background(func() {
			res, err := app.fonnte.SendTextMessage(order.OrderAccount.PhoneNumber, message, order.OrderAccount.CountryCode)
			if err != nil {
				app.appendOrderLogDBOnly(order.ID, order.Invoice, "frontCreateOrderHandler", fmt.Sprintf("[ERROR] Failed to send order new message: %v", err))
				app.logError(1, app.stageTrack("frontCreateOrderHandler", order.Invoice, "failed to send order new message"), slog.Any("error", err), slog.Any("response", res))
				return
			}

			app.appendOrderLogDBOnly(order.ID, order.Invoice, "frontCreateOrderHandler", "[Success] Order new message sent to user")
		})
	}

	// Bentuk response payment data untuk client.
	order.OrderPayment.PaymentData = app.sanitizePaymentDataForResponse(order.OrderPayment.PaymentData)

	// Kembalikan order yang tersimpan dan data payment yang sudah difilter.
	return ctx.JSON(http.StatusCreated, envelope{
		"order": order,
	})

}
