package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/digiflazz"
)

// callbackDigiflazzHandler godoc
// @Summary     Digiflazz callback
// @Description Receive order status callback from Digiflazz provider
// @Tags        Callbacks
// @Accept      json
// @Produce     json
// @Param       invoice path string true "Order invoice"
// @Success     200 {object} swaggerDigiflazzCallbackResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 403 {object} swagger403ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /callback/digiflazz/{invoice} [post]
func (app *application) callbackDigiflazzHandler(ctx *echo.Context) error {
	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return app.ErrBadRequest("invalid request body")
	}

	app.logger.Info(app.stageTrack("callbackDigiflazzHandler", "unknown", "received callback"))

	// stage: validate webhook signature
	signature := strings.TrimSpace(ctx.Request().Header.Get("X-Hub-Signature"))
	if !app.provider.digiflazz.ValidateWebhookSignature(body, signature) {
		app.logError(1, app.stageTrack("callbackDigiflazzHandler", "unknown", "invalid digiflazz webhook signature"))
		return app.ErrForbidden("invalid digiflazz webhook signature")
	}

	var payload digiflazz.ResponseEnvelope[digiflazz.TransactionResponse]
	if err := json.Unmarshal(body, &payload); err != nil {
		app.logError(1, app.stageTrack("callbackDigiflazzHandler", "unknown", "invalid digiflazz webhook payload"), slog.Any("error", err))
		return app.ErrBadRequest("invalid digiflazz webhook payload")
	}

	invoice := strings.TrimSpace(ctx.Param("invoice"))
	if invoice == "" {
		app.logError(1, app.stageTrack("callbackDigiflazzHandler", "unknown", "invoice path param is required"))
		return app.ErrBadRequest("invoice path param is required")
	}

	app.logger.Info(app.stageTrack("callbackDigiflazzHandler", invoice, "loading order by invoice"))

	order, err := app.models.Orders.GetOneByInvoice(invoice)
	if err != nil {
		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}

		return app.ErrInternalServer(err, app.stageTrack("callbackDigiflazzHandler", invoice, " [Digiflazz Callback] failed to load order by invoice"), ctx.Request())
	}

	// append log: received callback from digiflazz
	refID := strings.TrimSpace(payload.Data.RefID)
	log := fmt.Sprintf("[Digiflazz Callback] RC: %s, RefID: %s, Status: %s", strings.TrimSpace(payload.Data.RC), refID, strings.TrimSpace(payload.Data.Status))
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDigiflazzHandler", log)

	// stage: mapping digiflazz transaction status
	log = "[Stage] Mapping Digiflazz transaction status"
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDigiflazzHandler", log)

	order.Status = app.mapDigiflazzTransactionStatus(payload.Data.RC, payload.Data.Status, payload.Data.Message)

	// save digiflazz response to order.OrderProvider.Data
	responseData, err := json.Marshal(payload.Data)
	if err != nil {
		log := fmt.Sprintf("[ERROR] Failed to marshal digiflazz response: %v", err)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDigiflazzHandler", log)
		app.logError(1, app.stageTrack("callbackDigiflazzHandler", invoice, "failed to marshal digiflazz response"), slog.Any("error", err))

		return app.ErrInternalServer(err, app.stageTrack("callbackDigiflazzHandler", invoice, "failed to marshal digiflazz response"), ctx.Request())
	}
	order.OrderProvider.Data = responseData

	// stage: persisting order state change
	log = fmt.Sprintf("[Stage] Persisting order status: %s", order.Status)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDigiflazzHandler", log)

	if err := app.models.Orders.UpdateOne(order); err != nil {
		log := fmt.Sprintf("[ERROR] Failed to persist order update: %v", err)
		app.appendOrderLogDBOnly(order.ID, order.Invoice, "callbackDigiflazzHandler", log)
		app.logError(1, app.stageTrack("callbackDigiflazzHandler", invoice, "failed to update order status"), slog.Any("error", err))

		if err == data.ErrRecordNotFound {
			return app.ErrNotFoundRecord()
		}
		return app.ErrInternalServer(err, app.stageTrack("callbackDigiflazzHandler", invoice, "failed to update order status"), ctx.Request())
	}

	// log: callback processing completed successfully
	log = fmt.Sprintf("[Success] Digiflazz callback processed successfully. Status: %s", order.Status)
	app.appendOrderLogWithTerminal(order.ID, order.Invoice, "callbackDigiflazzHandler", log)

	return ctx.JSON(http.StatusOK, envelope{
		"message": "digiflazz callback processed",
		"invoice": invoice,
		"ref_id":  refID,
		"status":  order.Status,
	})
}

func (app *application) mapDigiflazzTransactionStatus(rc, status, message string) data.OrderStatus {
	rc = strings.TrimSpace(rc)
	statusUpper := strings.ToUpper(strings.TrimSpace(status))
	messageUpper := strings.ToUpper(strings.TrimSpace(message))

	if rc == "00" || strings.Contains(statusUpper, "SUKSES") || strings.Contains(messageUpper, "SUKSES") || strings.Contains(messageUpper, "SUCCESS") {
		return data.OrderStatusSuccess
	}

	if rc == "03" || strings.Contains(statusUpper, "PENDING") || strings.Contains(messageUpper, "PENDING") || strings.Contains(messageUpper, "PROCESS") {
		return data.OrderStatusProcessing
	}

	if rc == "02" || strings.Contains(statusUpper, "GAGAL") || strings.Contains(messageUpper, "GAGAL") || strings.Contains(messageUpper, "FAILED") {
		return data.OrderStatusFailed
	}

	if strings.Contains(statusUpper, "BATAL") || strings.Contains(messageUpper, "BATAL") || strings.Contains(messageUpper, "CANCEL") {
		return data.OrderStatusCancelled
	}

	return data.OrderStatusProcessing
}
