package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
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
