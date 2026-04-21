package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/duitku"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

// resolvePublicBaseURL membentuk base URL publik dari request yang masuk.
func (app *application) resolvePublicBaseURL(ctx *echo.Context) string {
	// Default ke HTTP jika tidak ada petunjuk TLS/proxy.
	requestScheme := "http"
	if ctx.Request().Header.Get("X-Forwarded-Proto") == "https" || ctx.Request().TLS != nil {
		// Naikkan ke HTTPS bila request memang datang lewat HTTPS.
		requestScheme = "https"
	}

	return fmt.Sprintf("%s://%s", requestScheme, ctx.Request().Host)
}

// buildCustomerVAName memilih nama customer paling representatif untuk Duitku.
func (app *application) buildCustomerVAName(account *data.OrderAccount) string {
	// Prioritas pertama: username.
	customerName := strings.TrimSpace(account.Username)
	if customerName == "" {
		// Kalau tidak ada username, pakai nomor telepon.
		customerName = strings.TrimSpace(account.PhoneNumber)
	}
	if customerName == "" {
		// Fallback terakhir agar tidak kosong.
		customerName = "Pelanggan Bocilmayo"
	}
	if len(customerName) > 20 {
		// Potong agar tetap aman untuk field nama VA.
		customerName = customerName[:20]
	}

	return customerName
}

// stringFromEnvelope mengambil string dari envelope dengan aman.
func (app *application) stringFromEnvelope(data envelope, key string) string {
	// Pastikan key benar-benar ada.
	value, ok := data[key]
	if !ok || value == nil {
		return ""
	}

	// Hanya terima value bertipe string.
	stringValue, ok := value.(string)
	if !ok {
		return ""
	}

	return stringValue
}

// int64FromEnvelope mengambil integer dari envelope dengan casting yang aman.
func (app *application) int64FromEnvelope(data envelope, key string) int64 {
	// Pastikan key ada.
	value, ok := data[key]
	if !ok || value == nil {
		return 0
	}

	// Handle beberapa tipe numerik yang umum muncul saat JSON decode.
	switch typedValue := value.(type) {
	case int64:
		return typedValue
	case int:
		return int64(typedValue)
	case float64:
		return int64(typedValue)
	default:
		return 0
	}
}

// generateOrderInvoiceCode membuat kode invoice unik untuk order.
func (app *application) generateOrderInvoiceCode() string {
	return fmt.Sprintf("BCM-%d", time.Now().UnixNano())
}

func (app *application) logWithCallerSkip(level slog.Level, message string, callerSkip int, args ...any) {
	if app.logger == nil {
		return
	}

	pcs := make([]uintptr, 1)
	pcCount := runtime.Callers(2+callerSkip, pcs)

	var pc uintptr
	if pcCount > 0 {
		pc = pcs[0]
	}

	record := slog.NewRecord(time.Now(), level, message, pc)
	record.Add(args...)

	_ = app.logger.Handler().Handle(context.Background(), record)
}

func (app *application) appendOrderLogWithTerminal(orderID int64, invoice, scope, message string) {
	if err := app.models.Orders.AppendLog(orderID, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append order log"),
			1,
			slog.String("invoice", invoice),
			slog.String("order_log", message),
			slog.Any("error", err),
		)
		return
	}

	terminalMessage := app.stageTrack(scope, invoice, message)
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(message)), "[ERROR]") {
		app.logWithCallerSkip(slog.LevelError, terminalMessage, 1, slog.String("invoice", invoice))
		return
	}

	app.logWithCallerSkip(slog.LevelInfo, terminalMessage, 1, slog.String("invoice", invoice))
}

func (app *application) appendOrderLogDBOnly(orderID int64, invoice, scope, message string) {
	if err := app.models.Orders.AppendLog(orderID, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append order log"),
			1,
			slog.String("invoice", invoice),
			slog.String("order_log", message),
			slog.Any("error", err),
		)
	}
}

func (app *application) resolveOrderAccount(order *data.Order, input dto.CreateOrderRequest) error {
	// Jika user login / punya akun terdaftar, ambil data dari database.
	if input.OrderAccount.ID != 0 {
		account, err := app.models.Users.GetOneByID(input.OrderAccount.ID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				return app.ErrFailedValidation(envelope{
					"order_account.id": "user account with the given id does not exist",
				})
			default:
				msg := app.stageTrack("resolveOrderAccount", strconv.FormatInt(input.OrderAccount.ID, 10), "failed to get user account by id")
				return app.ErrInternalServer(err, msg, nil)
			}
		}

		// Snapshot data account ke order.
		order.OrderAccount = &data.OrderAccount{
			Username:    account.Username,
			PhoneNumber: account.PhoneNumber,
			CountryCode: account.CountryCode,
			ReferenceID: account.ID,
		}
		return nil
	}

	// Jika guest, pakai data yang dikirim di request.
	order.OrderAccount = &data.OrderAccount{
		PhoneNumber: input.OrderAccount.PhoneNumber,
		CountryCode: input.OrderAccount.CountryCode,
	}

	return nil
}

func (app *application) resolveOrderProduct(order *data.Order, input dto.CreateOrderRequest) error {
	// Ambil produk yang dibeli dari database.
	product, err := app.models.Products.GetOneByID(input.OrderProduct.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{
				"order_product.id": "product with the given id does not exist",
			})
		default:
			msg := app.stageTrack("resolveOrderProduct", strconv.FormatInt(input.OrderProduct.ID, 10), "failed to get product by id")
			return app.ErrInternalServer(err, msg, nil)
		}
	}

	provider, err := app.models.ProductProviders.GetOneForProduct(input.OrderProduct.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{
				"order_product.id": "product provider for the given product id is not found",
			})
		default:
			msg := app.stageTrack("resolveOrderProduct", strconv.FormatInt(input.OrderProduct.ID, 10), "failed to get product provider for product")
			return app.ErrInternalServer(err, msg, nil)
		}
	}

	// Snapshot informasi dasar produk ke order.
	order.OrderProduct = &data.OrderProduct{
		Name:        product.Name,
		SKU:         product.SKU,
		Quantity:    1,
		ReferenceID: product.ID,
	}

	order.OrderProvider = &data.OrderProvider{
		Name: provider.Name,
	}

	// Tentukan harga berdasarkan apakah customer member atau guest.
	if order.OrderAccount.ReferenceID != 0 {
		order.OrderProduct.Price = product.PriceMember
	} else {
		order.OrderProduct.Price = product.PriceNonMember
	}

	return nil
}

func (app *application) resolveOrderGame(order *data.Order, input dto.CreateOrderRequest) error {
	// Ambil game target dari database.
	game, err := app.models.Games.GetOneForProduct(input.OrderProduct.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{
				"order_product.id": "the product is not associated with any game",
			})
		default:
			msg := app.stageTrack("resolveOrderGame", strconv.FormatInt(input.OrderProduct.ID, 10), "failed to get game for product")
			return app.ErrInternalServer(err, msg, nil)
		}
	}

	// Cegah target field duplikat dalam request.
	if hasDuplicateID := utility.HasDuplicateBy(input.TargetFields, func(tf dto.PayloadTargetField) string {
		return tf.ID
	}); hasDuplicateID {
		// ID target field harus unik.
		return app.ErrFailedValidation(envelope{
			"target_fields": "target field ids must be unique",
		})
	}

	// Jumlah target field harus cocok dengan definisi game.
	if len(input.TargetFields) != len(game.TargetFields) {
		// Kurang / lebih field berarti payload tidak valid.
		return app.ErrFailedValidation(envelope{
			"target_fields": "the number of target fields provided does not match the number of target fields required by the game",
		})
	}

	// Isi value user ke target field game satu per satu.
	for _, inputTargetField := range input.TargetFields {
		gameTargetField, found := utility.Find(game.TargetFields, func(targetField *data.TargetField) bool {
			return targetField.ID == inputTargetField.ID
		})
		if !found {
			// Field yang dikirim user tidak dikenal oleh game ini.
			return app.ErrFailedValidation(envelope{
				"target_fields": fmt.Sprintf("target field with id %s is not found by the game", inputTargetField.ID),
			})
		}
		// Simpan value user ke snapshot target field.
		gameTargetField.UserValue = inputTargetField.UserValue
	}

	// Snapshot game ke order.
	order.OrderGame = &data.OrderGame{
		Name:         game.Name,
		ReferenceID:  game.ID,
		Slug:         game.Slug,
		Provider:     game.Provider,
		TargetFields: game.TargetFields,
	}

	return nil
}

func (app *application) resolveOrderPaymentMethod(order *data.Order, input dto.CreateOrderRequest) error {
	// Ambil payment method dari database.
	paymentMethod, err := app.models.PaymentMethods.GetOneByID(input.OrderPaymentMethod.ID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrFailedValidation(envelope{
				"order_payment_method.id": "payment method with the given id does not exist",
			})
		default:
			msg := app.stageTrack("resolveOrderPaymentMethod", strconv.FormatInt(input.OrderPaymentMethod.ID, 10), "failed to get payment method by id")
			return app.ErrInternalServer(err, msg, nil)
		}
	}

	// Snapshot metadata payment method ke order.
	order.OrderPaymentMethod = &data.OrderPaymentMethod{
		Name:        paymentMethod.Name,
		Code:        paymentMethod.Code,
		Provider:    paymentMethod.Provider,
		FeeFlat:     paymentMethod.FeeFlat,
		FeePercent:  paymentMethod.FeePercent,
		ReferenceID: paymentMethod.ID,
	}

	return nil
}

func (app *application) calculateOrderFee(baseAmount int, paymentMethod *data.OrderPaymentMethod) int {
	// Fee persentase dihitung dulu jika ada.
	if paymentMethod.FeePercent != 0 {
		return int(float64(baseAmount) * (paymentMethod.FeePercent / 100))
	}

	// Jika tidak ada persentase, pakai fee flat.
	if paymentMethod.FeeFlat != 0 {
		return paymentMethod.FeeFlat
	}

	// Kalau dua-duanya kosong, fee nol.
	return 0
}

func (app *application) createOrderPaymentData(ctx *echo.Context, order *data.Order) error {
	var pd = &data.PaymentData{
		MerchantOrderID:   order.Invoice,
		PaymentMethodCode: order.OrderPaymentMethod.Code,
		PaymentMethodID:   order.OrderPaymentMethod.ReferenceID,
		Channel:           order.OrderPaymentMethod.Name,
	}

	switch order.OrderPaymentMethod.Provider {

	case data.PaymentMethodProviderDuitku:
		itemDetails := []duitku.ItemDetail{
			{
				Name:     order.OrderProduct.Name,
				Price:    order.OrderProduct.Price,
				Quantity: order.OrderProduct.Quantity,
			},
		}
		if order.OrderPayment.FeeAmount > 0 {
			itemDetails = append(itemDetails, duitku.ItemDetail{
				Name:     "Payment Fee",
				Price:    order.OrderPayment.FeeAmount,
				Quantity: 1,
			})
		}

		// Panggil Duitku untuk membuat transaksi.
		duitkuResponse, err := app.duitku.CreateTransaction(ctx.Request().Context(), duitku.CreateTransactionRequest{
			PaymentAmount:   order.OrderPayment.TotalAmount,
			PaymentMethod:   order.OrderPaymentMethod.Code,
			MerchantOrderID: order.Invoice,
			ProductDetails:  order.OrderProduct.Name,
			Email:           "customer@bocilmayo.local",
			CustomerVAName:  app.buildCustomerVAName(order.OrderAccount),
			PhoneNumber:     strings.TrimSpace(order.OrderAccount.PhoneNumber),
			CallbackURL:     app.config.Duitku.OrderCallbackURL,
			ReturnURL:       app.config.Duitku.OrderReturnURL,
			ExpiryPeriod:    app.config.Duitku.ExpiryPeriod,
			ItemDetails:     itemDetails,
		})
		if err != nil {
			// Jika gateway gagal, request order gagal juga.
			return app.ErrInternalServer(err, "[createOrderHandler] failed to create duitku transaction", ctx.Request())
		}

		amount, err := strconv.ParseInt(duitkuResponse.Amount, 10, 64)
		if err != nil {
			// Jika response gateway tidak sesuai format, anggap ini error juga.
			return app.ErrInternalServer(fmt.Errorf("invalid payment amount format in duitku response: %w", err), "[createOrderHandler] invalid duitku response", ctx.Request())
		}

		// Simpan response gateway ke payload yang nanti ditulis ke DB dan dikirim ke client.
		data := &data.PaymentDetail{
			Provider:      string(order.OrderPaymentMethod.Provider),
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
		pd.Data = data

	default: // This is for manual and other providers.
		pd.Data = &data.PaymentDetail{
			Provider:      string(order.OrderPaymentMethod.Provider),
			Amount:        int64(order.OrderPayment.TotalAmount),
			StatusMessage: "MANUAL_CHECK",
		}
	}

	order.OrderPayment.PaymentData = pd
	return nil
}

// sanitizePaymentDataForResponse menjaga payload payment di response tetap aman.
func (app *application) sanitizePaymentDataForResponse(pd *data.PaymentData) *data.PaymentData {
	result := &data.PaymentData{
		MerchantOrderID:   pd.MerchantOrderID,
		PaymentMethodCode: pd.PaymentMethodCode,
		PaymentMethodID:   pd.PaymentMethodID,
		Channel:           pd.Channel,
	}

	if pd.Data != nil {
		result.Data = &data.PaymentDetail{
			Provider:      pd.Data.Provider,
			Reference:     pd.Data.Reference,
			PaymentURL:    pd.Data.PaymentURL,
			VANumber:      pd.Data.VANumber,
			QRString:      pd.Data.QRString,
			AppURL:        pd.Data.AppURL,
			StatusMessage: pd.Data.StatusMessage,
			Amount:        pd.Data.Amount,
			StatusCode:    pd.Data.StatusCode,
		}
	}

	return result
}
