package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/duitku"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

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

	// Siapkan aggregate order yang akan diisi bertahap.
	order := new(data.Order)

	// Resolve data account pelanggan.
	if err := app.resolveOrderAccount(order, input, ctx); err != nil {
		return err
	}

	// Resolve data produk yang dibeli.
	if err := app.resolveOrderProduct(order, input, ctx); err != nil {
		return err
	}

	// Resolve data game beserta target fields yang diisi user.
	if err := app.resolveOrderGame(order, input, ctx); err != nil {
		return err
	}

	// Resolve payment method dan snapshot metadata payment.
	paymentMethod, err := app.resolveOrderPaymentMethod(order, input, ctx)
	if err != nil {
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
	// Set status awal order.
	order.Status = data.OrderStatusPending
	order.Note = "waiting payment"

	// Buat merchant order ID/invoice unik untuk transaksi.
	order.Invoice = app.generateOrderInvoiceCode()

	// Bangun data payment gateway yang akan disimpan dan dikirim ke client.
	paymentData, err := app.buildOrderPaymentData(ctx, order, paymentMethod, order.Invoice)
	if err != nil {
		return err
	}

	// Simpan payload payment gateway sebagai struct snapshot yang siap di-serialize ke kolom JSON.
	order.OrderPayment.PaymentData = app.buildOrderPaymentDataModel(paymentData)

	// Persist seluruh aggregate order.
	if err := app.models.Orders.InsertOne(order); err != nil {
		// Gagal simpan order adalah error internal.
		return app.ErrInternalServer(err, "[frontCreateOrderHandler] failed to insert order to database", ctx.Request())
	}

	// Bentuk response payment data untuk client.
	pd := app.buildOrderPaymentDataResponse(paymentData)
	order.OrderPayment.PaymentData = app.buildOrderPaymentDataModelFromResponse(pd)

	// Kembalikan order yang tersimpan dan data payment yang sudah difilter.
	return ctx.JSON(http.StatusCreated, envelope{
		"order": order,
	})

}

func (app *application) resolveOrderAccount(order *data.Order, input dto.CreateOrderRequest, ctx *echo.Context) error {
	// Jika user login / punya akun terdaftar, ambil data dari database.
	if input.OrderAccount.ID != 0 {
		account, err := app.models.Users.GetOneByID(input.OrderAccount.ID)
		if err != nil {
			// Account dengan ID tersebut tidak ditemukan.
			return app.ErrFailedValidation(envelope{
				"order_account.id": "user account with the given id does not exist",
			})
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

func (app *application) resolveOrderProduct(order *data.Order, input dto.CreateOrderRequest, ctx *echo.Context) error {
	// Ambil produk yang dibeli dari database.
	product, err := app.models.Products.GetOneByID(input.OrderProduct.ID)
	if err != nil {
		// Produk tidak ditemukan.
		return app.ErrFailedValidation(envelope{
			"order_product.id": "product with the given id does not exist",
		})
	}

	// Snapshot informasi dasar produk ke order.
	order.OrderProduct = &data.OrderProduct{
		Name:        product.Name,
		SKU:         product.SKU,
		Quantity:    1,
		ReferenceID: product.ID,
	}

	// Tentukan harga berdasarkan apakah customer member atau guest.
	if order.OrderAccount.ReferenceID != 0 {
		order.OrderProduct.Price = product.PriceMember
	} else {
		order.OrderProduct.Price = product.PriceNonMember
	}

	return nil
}

func (app *application) resolveOrderGame(order *data.Order, input dto.CreateOrderRequest, ctx *echo.Context) error {
	// Ambil game target dari database.
	game, err := app.models.Games.GetOneForProduct(input.OrderProduct.ID)
	if err != nil {
		// Game tidak ditemukan.
		return app.ErrFailedValidation(envelope{
			"order_game.id": "game with the given id does not exist",
		})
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

func (app *application) resolveOrderPaymentMethod(order *data.Order, input dto.CreateOrderRequest, ctx *echo.Context) (*data.PaymentMethod, error) {
	// Ambil payment method dari database.
	paymentMethod, err := app.models.PaymentMethods.GetOneByID(input.OrderPaymentMethod.ID)
	if err != nil {
		// Payment method tidak ditemukan.
		return nil, app.ErrFailedValidation(envelope{
			"order_payment_method.id": "payment method with the given id does not exist",
		})
	}

	// Snapshot metadata payment method ke order.
	order.OrderPaymentMethod = &data.OrderPaymentMethod{
		Name:        paymentMethod.Name,
		Provider:    paymentMethod.Provider,
		FeeFlat:     paymentMethod.FeeFlat,
		FeePercent:  paymentMethod.FeePercent,
		ReferenceID: paymentMethod.ID,
	}

	return paymentMethod, nil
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

func (app *application) buildOrderPaymentData(ctx *echo.Context, order *data.Order, paymentMethod *data.PaymentMethod, merchantOrderID string) (envelope, error) {
	// Bentuk payload dasar yang akan selalu dikirim balik ke client.
	paymentData := envelope{
		"provider":            order.OrderPaymentMethod.Provider,
		"payment_method_id":   paymentMethod.ID,
		"payment_method_code": paymentMethod.Code,
		"merchant_order_id":   merchantOrderID,
	}

	if order.OrderPaymentMethod.Provider != data.PaymentMethodProviderDuitku {
		// Provider non-Duitku belum butuh payload tambahan.
		return paymentData, nil
	}

	// Bangun URL publik untuk callback/return target.
	publicBaseURL := app.resolvePublicBaseURL(ctx)
	// Buat nama customer yang aman untuk VA.
	customerVAName := app.buildCustomerVAName(order.OrderAccount)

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
		PaymentMethod:   paymentMethod.Code,
		MerchantOrderID: merchantOrderID,
		ProductDetails:  order.OrderProduct.Name,
		Email:           "customer@bocilmayo.local",
		CustomerVAName:  customerVAName,
		PhoneNumber:     strings.TrimSpace(order.OrderAccount.PhoneNumber),
		CallbackURL:     publicBaseURL + "/api/v1/healthcheck",
		ReturnURL:       app.config.Duitku.ReturnURL,
		ExpiryPeriod:    app.config.Duitku.ExpiryPeriod,
		ItemDetails:     itemDetails,
	})
	if err != nil {
		// Jika gateway gagal, request order gagal juga.
		return nil, app.ErrInternalServer(err, "[createOrderHandler] failed to create duitku transaction", ctx.Request())
	}

	// Simpan response gateway ke payload yang nanti ditulis ke DB dan dikirim ke client.
	paymentData["duitku"] = duitkuResponse

	return paymentData, nil
}

// orderPaymentDataResponse adalah bentuk aman dari payment data untuk response API.
type orderPaymentDataResponse struct {
	Provider          string                     `json:"provider"`
	PaymentMethodID   int64                      `json:"payment_method_id"`
	PaymentMethodCode string                     `json:"payment_method_code"`
	MerchantOrderID   string                     `json:"merchant_order_id"`
	Duitku            *orderPaymentDuitkuPayload `json:"duitku,omitempty"`
}

// orderPaymentDuitkuPayload menyimpan field Duitku yang boleh tampil ke client.
type orderPaymentDuitkuPayload struct {
	Reference     string `json:"reference,omitempty"`
	PaymentURL    string `json:"paymentUrl,omitempty"`
	VANumber      string `json:"vaNumber,omitempty"`
	QRString      string `json:"qrString,omitempty"`
	AppURL        string `json:"appUrl,omitempty"`
	StatusMessage string `json:"statusMessage,omitempty"`
}

// buildOrderPaymentDataResponse menyaring payment data agar response tetap aman.
func (app *application) buildOrderPaymentDataResponse(paymentData envelope) orderPaymentDataResponse {
	// Ambil field umum dari payload payment.
	response := orderPaymentDataResponse{
		Provider:          app.stringFromEnvelope(paymentData, "provider"),
		PaymentMethodID:   app.int64FromEnvelope(paymentData, "payment_method_id"),
		PaymentMethodCode: app.stringFromEnvelope(paymentData, "payment_method_code"),
		MerchantOrderID:   app.stringFromEnvelope(paymentData, "merchant_order_id"),
	}

	// Jika tidak ada data Duitku, response cukup sampai sini.
	duitkuData, ok := paymentData["duitku"]
	if !ok {
		return response
	}

	// Hanya serialize tipe response Duitku yang memang diizinkan.
	duitkuMap, ok := duitkuData.(*duitku.CreateTransactionResponse)
	if ok && duitkuMap != nil {
		response.Duitku = &orderPaymentDuitkuPayload{
			Reference:     duitkuMap.Reference,
			PaymentURL:    duitkuMap.PaymentURL,
			VANumber:      duitkuMap.VANumber,
			QRString:      duitkuMap.QRString,
			AppURL:        duitkuMap.AppURL,
			StatusMessage: duitkuMap.StatusMessage,
		}
	}

	return response
}

// buildOrderPaymentDataModel mengubah envelope payment ke model data yang disimpan di DB.
func (app *application) buildOrderPaymentDataModel(paymentData envelope) *data.PaymentData {
	result := &data.PaymentData{
		MerchantOrderID:   app.stringFromEnvelope(paymentData, "merchant_order_id"),
		PaymentMethodCode: app.stringFromEnvelope(paymentData, "payment_method_code"),
		PaymentMethodID:   app.int64FromEnvelope(paymentData, "payment_method_id"),
		Channel:           app.stringFromEnvelope(paymentData, "provider"),
	}

	duitkuData, ok := paymentData["duitku"]
	if !ok {
		return result
	}

	duitkuResp, ok := duitkuData.(*duitku.CreateTransactionResponse)
	if ok && duitkuResp != nil {
		result.Data = &data.PaymentDetail{
			Provider:      result.Channel,
			MerchantCode:  duitkuResp.MerchantCode,
			Reference:     duitkuResp.Reference,
			PaymentURL:    duitkuResp.PaymentURL,
			VANumber:      duitkuResp.VANumber,
			QRString:      duitkuResp.QRString,
			AppURL:        duitkuResp.AppURL,
			StatusCode:    duitkuResp.StatusCode,
			StatusMessage: duitkuResp.StatusMessage,
		}
	}

	return result
}

// buildOrderPaymentDataModelFromResponse menjaga payload payment di response tetap aman.
func (app *application) buildOrderPaymentDataModelFromResponse(pd orderPaymentDataResponse) *data.PaymentData {
	result := &data.PaymentData{
		MerchantOrderID:   pd.MerchantOrderID,
		PaymentMethodCode: pd.PaymentMethodCode,
		PaymentMethodID:   pd.PaymentMethodID,
		Channel:           pd.Provider,
	}

	if pd.Duitku != nil {
		result.Data = &data.PaymentDetail{
			Provider:      pd.Provider,
			Reference:     pd.Duitku.Reference,
			PaymentURL:    pd.Duitku.PaymentURL,
			VANumber:      pd.Duitku.VANumber,
			QRString:      pd.Duitku.QRString,
			AppURL:        pd.Duitku.AppURL,
			StatusMessage: pd.Duitku.StatusMessage,
		}
	}

	return result
}
