package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/digiflazz"
	"github.com/ucok-man/bocilmayo-backend/internal/duitku"
)

// callbackDuitkuOrderHandler godoc
// @Summary     Duitku order callback
// @Description Receive payment callback for order transactions from Duitku
// @Tags        Callbacks
// @Accept      json
// @Produce     json
// @Param       body body dto.DuitkuCallbackRequest true "Duitku callback payload"
// @Success     200 {object} swaggerDuitkuCallbackResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /callback/duitku/order [post]
func (app *application) callbackDuitkuOrderHandler(ctx *echo.Context) error {
	// Bind payload callback dari Duitku ke DTO khusus request.
	var input dto.DuitkuCallbackRequest
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	// Rapikan nilai input sebelum divalidasi dan diproses lanjut.
	input.MerchantCode = strings.TrimSpace(input.MerchantCode)
	input.Amount = strings.TrimSpace(input.Amount)
	input.MerchantOrderID = strings.TrimSpace(input.MerchantOrderID)
	input.ProductDetail = strings.TrimSpace(input.ProductDetail)
	input.AdditionalParam = strings.TrimSpace(input.AdditionalParam)
	input.PaymentCode = strings.TrimSpace(input.PaymentCode)
	input.ResultCode = strings.TrimSpace(input.ResultCode)
	input.MerchantUserID = strings.TrimSpace(input.MerchantUserID)
	input.Reference = strings.TrimSpace(input.Reference)
	input.Signature = strings.TrimSpace(input.Signature)
	input.PublisherOrderID = strings.TrimSpace(input.PublisherOrderID)
	input.SPUserHash = strings.TrimSpace(input.SPUserHash)
	input.SettlementDate = strings.TrimSpace(input.SettlementDate)
	input.IssuerCode = strings.TrimSpace(input.IssuerCode)

	// Validasi struktur dan field wajib callback.
	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	// Ubah DTO request menjadi payload Duitku yang dipakai untuk cek signature.
	payload := duitku.CallbackPayload{
		MerchantCode:     input.MerchantCode,
		Amount:           input.Amount,
		MerchantOrderID:  input.MerchantOrderID,
		ProductDetail:    input.ProductDetail,
		AdditionalParam:  input.AdditionalParam,
		PaymentCode:      input.PaymentCode,
		ResultCode:       input.ResultCode,
		MerchantUserID:   input.MerchantUserID,
		Reference:        input.Reference,
		Signature:        input.Signature,
		PublisherOrderID: input.PublisherOrderID,
		SPUserHash:       input.SPUserHash,
		SettlementDate:   input.SettlementDate,
		IssuerCode:       input.IssuerCode,
	}

	app.logger.Info(app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "received callback"))

	// Pastikan callback benar-benar berasal dari Duitku.
	if !app.duitku.ValidateCallbackSignature(payload) {
		app.logError(1, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "invalid duitku callback signature"))
		return app.ErrForbidden(app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "invalid duitku callback signature"))
	}

	// Ambil order yang sesuai untuk memastikan callback cocok dengan data yang sudah tersimpan.
	order, err := app.models.Orders.GetOneByInvoice(payload.MerchantOrderID)
	if err != nil {
		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to load order by invoice"), ctx.Request())
	}

	// append log: received callback from payment gateway
	log := fmt.Sprintf("[Duitku Callback] Status code: %s, Payment code: %s", payload.ResultCode, payload.PaymentCode)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	// stage: validate order payment data exists
	log = "[Stage] Validating order payment data"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	if order.OrderPayment == nil || order.OrderPayment.PaymentData == nil {
		log := "[ERROR] Order payment data is missing"
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

		err := fmt.Errorf("order payment data is missing for invoice %s", payload.MerchantOrderID)
		msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "order payment data missing")
		return app.ErrInternalServer(err, msg, ctx.Request())
	}

	// stage: verify transaction status from gateway
	log = "[Stage] Verifying transaction status from Duitku"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	transaction, err := app.duitku.CheckTransaction(ctx.Request().Context(), payload.MerchantOrderID)
	if err != nil {
		log := fmt.Sprintf("[ERROR] Failed to verify transaction status: %v", err)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to check duitku transaction"), ctx.Request())
	}

	// stage: validate transaction amount matches order total
	log = "[Stage] Validating transaction amount"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	amount, err := strconv.ParseInt(strings.TrimSpace(transaction.Amount), 10, 64)
	if err != nil {
		log := fmt.Sprintf("[ERROR] Invalid transaction amount format: %v", err)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

		err := fmt.Errorf("invalid duitku transaction amount format: %w", err)
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "invalid duitku transaction amount"), ctx.Request())
	}
	if amount != int64(order.OrderPayment.TotalAmount) {
		log := fmt.Sprintf("[ERROR] Amount mismatch: got %d, expected %d", amount, order.OrderPayment.TotalAmount)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

		err := fmt.Errorf("duitku transaction amount mismatch: got %d want %d", amount, order.OrderPayment.TotalAmount)
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "duitku transaction amount mismatch"), ctx.Request())
	}

	// stage: merge and update payment data
	log = "[Stage] Merging callback data with payment record"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	// Merge payload baru ke payment data lama supaya metadata yang sudah ada tetap aman.
	paymentData := order.OrderPayment.PaymentData
	if paymentData == nil {
		paymentData = &data.PaymentData{}
	}
	if paymentData.Data == nil {
		paymentData.Data = &data.PaymentDetail{}
	}
	paymentData.MerchantOrderID = transaction.MerchantOrderID
	if payload.PaymentCode != "" {
		paymentData.PaymentMethodCode = payload.PaymentCode
	}
	paymentData.Channel = string(data.PaymentMethodProviderDuitku)
	paymentData.Data.Provider = string(data.PaymentMethodProviderDuitku)
	paymentData.Data.Reference = transaction.Reference
	paymentData.Data.Amount = amount
	paymentData.Data.StatusCode = transaction.StatusCode
	paymentData.Data.StatusMessage = transaction.StatusMessage

	// Terjemahkan status Duitku menjadi status order internal.
	status := app.mapDuitkuTransactionStatus(transaction.StatusCode, transaction.StatusMessage)
	var paidAt *time.Time
	if app.isDuitkuPaidStatus(transaction.StatusCode, transaction.StatusMessage) {
		now := time.Now().UTC()
		paidAt = &now
	}

	order.Status = status
	if order.OrderPayment != nil {
		order.OrderPayment.PaidAt = paidAt
		order.OrderPayment.PaymentData = paymentData
	}

	// stage: persist order state change
	log = fmt.Sprintf("[Stage] Persisting order status: %s", status)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	if err := app.models.Orders.UpdateOne(order); err != nil {
		log := fmt.Sprintf("[ERROR] Failed to persist order update: %v", err)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to update order from duitku callback"), ctx.Request())
	}

	// log: callback processing completed successfully
	log = fmt.Sprintf("[Success] Duitku callback processed successfully. Status: %s", status)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

	if app.isDuitkuPaidStatus(transaction.StatusCode, transaction.StatusMessage) {
		app.background(func() {
			// log: starting provider topup processing
			log := fmt.Sprintf("[Stage] Starting top-up processing with provider: %s", order.OrderProvider.Name)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDuitkuHandler", log)

			switch strings.ToLower(order.OrderProvider.Name) {
			case "digiflazz":
				if err := app.processDigiflazzTopUp(order); err != nil {
					msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to process digiflazz top up")
					app.logError(1, msg, slog.String("invoice", order.Invoice), slog.Any("error", err))

					log := fmt.Sprintf("[ERROR] Digiflazz top-up failed: %v", err)
					app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

					order.Status = data.OrderStatusFailed
					if err := app.models.Orders.UpdateOne(order); err != nil {
						msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to update order status to failed after digiflazz top up failure")
						app.logError(1, msg, slog.String("invoice", order.Invoice), slog.Any("error", err))
						app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", fmt.Sprintf("[ERROR] Failed to update order status after digiflazz top-up failure: %v", err))
						return
					}
				}
				return

			case "manual":
				if err := app.processManualTopUp(order); err != nil {
					msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to process manual top up")
					app.logError(1, msg, slog.String("invoice", order.Invoice), slog.Any("error", err))

					log := fmt.Sprintf("[ERROR] Manual top-up failed: %v", err)
					app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

					order.Status = data.OrderStatusFailed
					if err := app.models.Orders.UpdateOne(order); err != nil {
						msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to update order status to failed after manual top up failure")
						app.logError(1, msg, slog.String("invoice", order.Invoice), slog.Any("error", err))
						app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", fmt.Sprintf("[ERROR] Failed to update order status after manual top-up failure: %v", err))
						return
					}
				}
				return

			default:
				msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "unknown product provider for top up processing")
				app.logError(1, msg, slog.String("invoice", order.Invoice), slog.String("provider", order.OrderProvider.Name))

				log := fmt.Sprintf("[ERROR] Unknown provider: %s", order.OrderProvider.Name)
				app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", log)

				order.Status = data.OrderStatusFailed
				if err := app.models.Orders.UpdateOne(order); err != nil {
					msg := app.stageTrack("callbackDuitkuHandler", payload.MerchantOrderID, "failed to update order status to failed after unknown provider")
					app.logError(1, msg, slog.String("invoice", order.Invoice), slog.Any("error", err))
					app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDuitkuHandler", fmt.Sprintf("[ERROR] Failed to update order status after unknown provider: %v", err))
				}
				return
			}
		})
	}

	// Balas 200 OK agar Duitku menganggap callback sudah diterima.
	return ctx.JSON(http.StatusOK, envelope{
		"message":           "duitku callback processed",
		"merchant_order_id": transaction.MerchantOrderID,
		"status":            status,
	})
}

// callbackDuitkuTopUpHandler godoc
// @Summary     Duitku topup callback
// @Description Receive payment callback for topup transactions from Duitku
// @Tags        Callbacks
// @Accept      json
// @Produce     json
// @Param       body body dto.DuitkuCallbackRequest true "Duitku callback payload"
// @Success     200 {object} swaggerDuitkuCallbackResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /callback/duitku/topup [post]
// @Router      /callback/duitku/topup [get]
func (app *application) callbackDuitkuTopUpHandler(ctx *echo.Context) error {
	var input dto.DuitkuCallbackRequest
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	input.MerchantCode = strings.TrimSpace(input.MerchantCode)
	input.Amount = strings.TrimSpace(input.Amount)
	input.MerchantOrderID = strings.TrimSpace(input.MerchantOrderID)
	input.ProductDetail = strings.TrimSpace(input.ProductDetail)
	input.AdditionalParam = strings.TrimSpace(input.AdditionalParam)
	input.PaymentCode = strings.TrimSpace(input.PaymentCode)
	input.ResultCode = strings.TrimSpace(input.ResultCode)
	input.MerchantUserID = strings.TrimSpace(input.MerchantUserID)
	input.Reference = strings.TrimSpace(input.Reference)
	input.Signature = strings.TrimSpace(input.Signature)
	input.PublisherOrderID = strings.TrimSpace(input.PublisherOrderID)
	input.SPUserHash = strings.TrimSpace(input.SPUserHash)
	input.SettlementDate = strings.TrimSpace(input.SettlementDate)
	input.IssuerCode = strings.TrimSpace(input.IssuerCode)

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	payload := duitku.CallbackPayload{
		MerchantCode:     input.MerchantCode,
		Amount:           input.Amount,
		MerchantOrderID:  input.MerchantOrderID,
		ProductDetail:    input.ProductDetail,
		AdditionalParam:  input.AdditionalParam,
		PaymentCode:      input.PaymentCode,
		ResultCode:       input.ResultCode,
		MerchantUserID:   input.MerchantUserID,
		Reference:        input.Reference,
		Signature:        input.Signature,
		PublisherOrderID: input.PublisherOrderID,
		SPUserHash:       input.SPUserHash,
		SettlementDate:   input.SettlementDate,
		IssuerCode:       input.IssuerCode,
	}

	app.logger.Info(app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "received callback"))

	if !app.duitku.ValidateCallbackSignature(payload) {
		app.logError(1, app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "invalid duitku callback signature"))
		return app.ErrForbidden(app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "invalid duitku callback signature"))
	}

	topup, err := app.models.Topups.GetOneByInvoice(payload.MerchantOrderID)
	if err != nil {
		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}
		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "failed to load topup by invoice"), ctx.Request())
	}

	log := fmt.Sprintf("[Duitku Callback] Status code: %s, Payment code: %s", payload.ResultCode, payload.PaymentCode)
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	log = "[Stage] Validating topup payment data"
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	if topup.TopupPayment == nil || topup.TopupPayment.PaymentData == nil {
		log = "[ERROR] Topup payment data is missing"
		app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

		err := fmt.Errorf("topup payment data is missing for invoice %s", payload.MerchantOrderID)
		msg := app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "topup payment data missing")
		return app.ErrInternalServer(err, msg, ctx.Request())
	}

	log = "[Stage] Verifying transaction status from Duitku"
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	transaction, err := app.duitku.CheckTransaction(ctx.Request().Context(), payload.MerchantOrderID)
	if err != nil {
		log = fmt.Sprintf("[ERROR] Failed to verify transaction status: %v", err)
		app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "failed to check duitku transaction"), ctx.Request())
	}

	log = "[Stage] Validating transaction amount"
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	amount, err := strconv.ParseInt(strings.TrimSpace(transaction.Amount), 10, 64)
	if err != nil {
		log = fmt.Sprintf("[ERROR] Invalid transaction amount format: %v", err)
		app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

		return app.ErrInternalServer(fmt.Errorf("invalid duitku transaction amount format: %w", err), app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "invalid duitku transaction amount"), ctx.Request())
	}
	if amount != int64(topup.TopupPayment.TotalAmount) {
		log = fmt.Sprintf("[ERROR] Amount mismatch: got %d, expected %d", amount, topup.TopupPayment.TotalAmount)
		app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

		return app.ErrInternalServer(fmt.Errorf("duitku transaction amount mismatch: got %d want %d", amount, topup.TopupPayment.TotalAmount), app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "duitku transaction amount mismatch"), ctx.Request())
	}

	log = "[Stage] Merging callback data with payment record"
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	paymentData := topup.TopupPayment.PaymentData
	if paymentData == nil {
		paymentData = &data.PaymentData{}
	}
	if paymentData.Data == nil {
		paymentData.Data = &data.PaymentDetail{}
	}
	paymentData.MerchantOrderID = transaction.MerchantOrderID
	if payload.PaymentCode != "" {
		paymentData.PaymentMethodCode = payload.PaymentCode
	}
	paymentData.Channel = string(data.PaymentMethodProviderDuitku)
	paymentData.Data.Provider = string(data.PaymentMethodProviderDuitku)
	paymentData.Data.Reference = transaction.Reference
	paymentData.Data.Amount = amount
	paymentData.Data.StatusCode = transaction.StatusCode
	paymentData.Data.StatusMessage = transaction.StatusMessage

	status := app.mapDuitkuTopupStatus(transaction.StatusCode, transaction.StatusMessage)
	wasAlreadySuccess := topup.Status == data.TopupStatusSuccess

	var paidAt *time.Time
	if app.isDuitkuPaidStatus(transaction.StatusCode, transaction.StatusMessage) {
		now := time.Now().UTC()
		paidAt = &now
	}

	topup.Status = status
	topup.TopupPayment.PaidAt = paidAt
	topup.TopupPayment.PaymentData = paymentData

	if app.isDuitkuPaidStatus(transaction.StatusCode, transaction.StatusMessage) && !wasAlreadySuccess {
		if topup.TopupAccount == nil || topup.TopupAccount.ReferenceID < 1 {
			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", fmt.Sprintf("[ERROR] Missing topup account reference id for invoice %s", payload.MerchantOrderID))

			return app.ErrInternalServer(fmt.Errorf("missing topup account reference id for invoice %s", payload.MerchantOrderID), app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "missing topup account reference id"), ctx.Request())
		}

		if err := app.models.Users.AddBalance(topup.TopupAccount.ReferenceID, int64(topup.TopupPayment.BaseAmount)); err != nil {
			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", fmt.Sprintf("[ERROR] Failed to add user balance: %v", err))

			return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "failed to add user balance"), ctx.Request())
		}

		log = fmt.Sprintf("[Success] User balance credited amount=%d user_id=%d", topup.TopupPayment.BaseAmount, topup.TopupAccount.ReferenceID)
		app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)
	}

	log = fmt.Sprintf("[Stage] Persisting topup status: %s", status)
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	if err := app.models.Topups.UpdateOne(topup); err != nil {
		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}

		app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", fmt.Sprintf("[ERROR] Failed to update topup from duitku callback: %v", err))

		return app.ErrInternalServer(err, app.stageTrack("callbackDuitkuTopUpHandler", payload.MerchantOrderID, "failed to update topup from duitku callback"), ctx.Request())
	}

	log = fmt.Sprintf("[Success] Duitku topup callback processed. Status: %s", status)
	app.appendTopupLogWihTerminal(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", log)

	if status == data.TopupStatusSuccess && !wasAlreadySuccess && topup.TopupAccount != nil {
		message, err := app.renderMessageTemplate("user-topup-success.tmpl", topup)
		if err != nil {
			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", fmt.Sprintf("[ERROR] Failed to render topup success template: %v", err))

			app.logError(1, app.stageTrack("callbackDuitkuTopUpHandler", topup.Invoice, "failed to render topup success template"), slog.Any("error", err))

			return ctx.JSON(http.StatusOK, envelope{
				"message":           "duitku topup callback processed",
				"merchant_order_id": transaction.MerchantOrderID,
				"status":            status,
			})
		}

		app.background(func() {
			res, err := app.fonnte.SendTextMessage(topup.TopupAccount.PhoneNumber, message, topup.TopupAccount.CountryCode)
			if err != nil {
				app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", fmt.Sprintf("[ERROR] Failed to send topup success message: %v", err))

				app.logError(1, app.stageTrack("callbackDuitkuTopUpHandler", topup.Invoice, "failed to send topup success message"), slog.Any("error", err), slog.Any("response", res))
				return
			}

			app.appendTopupLogDBOnly(topup.ID, topup.Invoice, "callbackDuitkuTopUpHandler", "[Success] Topup success message sent to user")
		})
	}

	return ctx.JSON(http.StatusOK, envelope{
		"message":           "duitku topup callback processed",
		"merchant_order_id": transaction.MerchantOrderID,
		"status":            status,
	})
}

func (app *application) mapDuitkuTransactionStatus(statusCode, statusMessage string) data.OrderStatus {
	code := strings.TrimSpace(statusCode)
	message := strings.ToUpper(strings.TrimSpace(statusMessage))

	switch code {
	case "00":
		return data.OrderStatusProcessing
	case "01":
		return data.OrderStatusProcessing
	case "02":
		return data.OrderStatusCancelled
	}

	switch {
	case strings.Contains(message, "SUCCESS"):
		return data.OrderStatusProcessing
	case strings.Contains(message, "PENDING"), strings.Contains(message, "PROCESS"):
		return data.OrderStatusProcessing
	case strings.Contains(message, "CANCEL"), strings.Contains(message, "EXPIRE"):
		return data.OrderStatusCancelled
	default:
		return data.OrderStatusFailed
	}
}

func (app *application) mapDuitkuTopupStatus(statusCode, statusMessage string) data.TopupStatus {
	code := strings.TrimSpace(statusCode)
	message := strings.ToUpper(strings.TrimSpace(statusMessage))

	switch code {
	case "00":
		return data.TopupStatusSuccess
	case "01":
		return data.TopupStatusPending
	case "02":
		return data.TopupStatusCancelled
	}

	switch {
	case strings.Contains(message, "SUCCESS"), strings.Contains(message, "PAID"), strings.Contains(message, "SETTLED"):
		return data.TopupStatusSuccess
	case strings.Contains(message, "PENDING"), strings.Contains(message, "PROCESS"):
		return data.TopupStatusPending
	case strings.Contains(message, "CANCEL"), strings.Contains(message, "EXPIRE"):
		return data.TopupStatusCancelled
	default:
		return data.TopupStatusCancelled
	}
}

func (app *application) isDuitkuPaidStatus(statusCode, statusMessage string) bool {
	code := strings.TrimSpace(statusCode)
	message := strings.ToUpper(strings.TrimSpace(statusMessage))

	if code == "00" {
		return true
	}

	return strings.Contains(message, "SUCCESS") || strings.Contains(message, "PAID") || strings.Contains(message, "SETTLED")
}

func (app *application) processDigiflazzTopUp(order *data.Order) error {
	// log: starting digiflazz topup process
	logEntry := "[Digiflazz TopUp] Starting top-up process"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// build customer id from target fields
	var customerNo string
	for _, tf := range order.OrderGame.TargetFields {
		value := strings.TrimSpace(tf.UserValue)
		customerNo = customerNo + value
	}

	// log: calling digiflazz api
	logEntry = fmt.Sprintf("[Digiflazz TopUp] Calling Digiflazz API with SKU: %s, Customer: %s", order.OrderProduct.SKU, customerNo)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

	response, err := app.provider.digiflazz.Topup(ctx, digiflazz.TopupRequest{
		BuyerSKUCode: strings.TrimSpace(order.OrderProduct.SKU),
		CustomerNo:   customerNo,
		RefID:        order.Invoice,
		CbURL:        app.config.Digiflazz.CallbackURL + "/" + order.Invoice,
	})
	if err != nil {
		logEntry := fmt.Sprintf("[ERROR] Digiflazz API call failed: %v", err)
		app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
		return err
	}

	// log: processing response from digiflazz
	logEntry = fmt.Sprintf("[Digiflazz TopUp] Received response with RC: %s, RefID: %s, msg: %s", response.RC, response.RefID, response.Message)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

	switch response.RC {
	case "00":
		order.Status = data.OrderStatusSuccess

		// Save digiflazz response to order.OrderProvider.Data
		responseData, err := json.Marshal(response)
		if err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to marshal digiflazz response: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}
		order.OrderProvider.Data = responseData

		if err := app.models.Orders.UpdateOne(order); err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to persist success status: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}

		logEntry := "[Success] Digiflazz top-up completed successfully"
		app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

		if order.OrderAccount == nil {
			return nil
		}

		message, err := app.renderMessageTemplate("user-order-success.tmpl", order)
		if err != nil {
			app.appendOrderLogDBOnly(order.ID, order.Invoice, "processDigiflazzTopUp", fmt.Sprintf("[ERROR] Failed to render order success template: %v", err))
			app.logError(1, app.stageTrack("processDigiflazzTopUp", order.Invoice, "failed to render order success template"), slog.Any("error", err))
			return nil
		}

		app.background(func() {
			res, err := app.fonnte.SendTextMessage(order.OrderAccount.PhoneNumber, message, order.OrderAccount.CountryCode)
			if err != nil {
				app.appendOrderLogDBOnly(order.ID, order.Invoice, "processDigiflazzTopUp", fmt.Sprintf("[ERROR] Failed to send order success message: %v", err))
				app.logError(1, app.stageTrack("processDigiflazzTopUp", order.Invoice, "failed to send order success message"), slog.Any("error", err), slog.Any("response", res))
				return
			}

			app.appendOrderLogDBOnly(order.ID, order.Invoice, "processDigiflazzTopUp", "[Success] Order success message sent to user")
		})

		return nil

	case "02":
		order.Status = data.OrderStatusFailed

		// Save digiflazz response to order.OrderProvider.Data
		responseData, err := json.Marshal(response)
		if err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to marshal digiflazz response: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}
		order.OrderProvider.Data = responseData

		if err := app.models.Orders.UpdateOne(order); err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to persist failed status: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}

		logEntry := "[ERROR] Digiflazz top-up rejected (RC: 02)"
		app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

		return nil

	default:
		// Still pending, we will rely on Digiflazz callback to update the status later.
		logEntry := fmt.Sprintf("[Pending] Digiflazz top-up pending (RC: %s). Awaiting callback.", response.RC)
		app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)

		// Save digiflazz response to order.OrderProvider.Data even for pending status
		responseData, err := json.Marshal(response)
		if err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to marshal digiflazz response: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}
		order.OrderProvider.Data = responseData

		if err := app.models.Orders.UpdateOne(order); err != nil {
			logEntry := fmt.Sprintf("[ERROR] Failed to save pending response data: %v", err)
			app.appendOrderLogWithTerminal(order.ID, order.Invoice, "processDigiflazzTopUp", logEntry)
			return err
		}
	}

	return nil
}

func (app *application) processManualTopUp(order *data.Order) error {
	// Implemented in a later stage when we have manual top up logic defined.
	return nil
}
