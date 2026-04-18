package duitku

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetPaymentMethods_SendsExpectedPayload(t *testing.T) {
	var capturedBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != getPaymentMethodPath {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}

		var err error
		capturedBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paymentFee":[],"responseCode":"00","responseMessage":"SUCCESS"}`))
	}))
	defer server.Close()

	client, err := New(Config{
		MerchantCode: "D1234",
		APIKey:       "secret",
		BaseURL:      server.URL,
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	dt := time.Date(2026, 4, 17, 10, 11, 12, 0, time.UTC)
	_, err = client.GetPaymentMethods(context.Background(), GetPaymentMethodsRequest{
		Amount:   10000,
		DateTime: dt,
	})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(capturedBody, &payload); err != nil {
		t.Fatalf("invalid json payload: %v", err)
	}

	if payload["merchantcode"] != "D1234" {
		t.Fatalf("unexpected merchantcode: %v", payload["merchantcode"])
	}
	if payload["datetime"] != "2026-04-17 10:11:12" {
		t.Fatalf("unexpected datetime: %v", payload["datetime"])
	}
	if payload["signature"] == "" {
		t.Fatal("signature should not be empty")
	}
}

func TestCreateTransaction_UnmarshalLegacyAppUrl(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"merchantCode":"D1234","reference":"REF001","paymentUrl":"https://example.com/pay","AppUrl":"myapp://pay","amount":"10000","statusCode":"00","statusMessage":"SUCCESS"}`))
	}))
	defer server.Close()

	client, err := New(Config{
		MerchantCode: "D1234",
		APIKey:       "secret",
		BaseURL:      server.URL,
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	res, err := client.CreateTransaction(context.Background(), CreateTransactionRequest{
		PaymentAmount:   10000,
		PaymentMethod:   "VA",
		MerchantOrderID: "ORDER-1",
		ProductDetails:  "Test Product",
		Email:           "test@example.com",
		CustomerVAName:  "John Doe",
		CallbackURL:     "https://example.com/callback",
		ReturnURL:       "https://example.com/return",
	})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if res.AppURL != "myapp://pay" {
		t.Fatalf("expected AppURL to be decoded from AppUrl, got: %q", res.AppURL)
	}
}

func TestValidateCallbackSignature(t *testing.T) {
	client, err := New(Config{
		MerchantCode: "D1234",
		APIKey:       "secret",
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	sig := client.CallbackSignature("10000", "ORDER-1")
	valid := client.ValidateCallbackSignature(CallbackPayload{
		MerchantCode:    "D1234",
		Amount:          "10000",
		MerchantOrderID: "ORDER-1",
		Signature:       sig,
	})
	if !valid {
		t.Fatal("expected callback signature to be valid")
	}

	invalidMerchant := client.ValidateCallbackSignature(CallbackPayload{
		MerchantCode:    "D9999",
		Amount:          "10000",
		MerchantOrderID: "ORDER-1",
		Signature:       sig,
	})
	if invalidMerchant {
		t.Fatal("expected callback to be invalid when merchant code does not match")
	}
}

func TestErrorResponse(t *testing.T) {
	err := &ErrorResponse{HTTPStatus: 400, Body: "bad request"}
	msg := err.Error()
	if !strings.Contains(msg, "http_status=400") {
		t.Fatalf("unexpected error message: %s", msg)
	}
}
