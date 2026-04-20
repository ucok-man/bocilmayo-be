package digiflazz

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckBalance_SendsExpectedPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != cekSaldoPath {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read body: %v", err)
		}

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("failed to decode payload: %v", err)
		}

		if payload["cmd"] != "deposit" {
			t.Fatalf("unexpected cmd: %v", payload["cmd"])
		}
		if payload["username"] != "demo-user" {
			t.Fatalf("unexpected username: %v", payload["username"])
		}
		if payload["sign"] == "" {
			t.Fatal("sign should not be empty")
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"deposit":12345.5}}`))
	}))
	defer server.Close()

	client, err := New(Config{Username: "demo-user", APIKey: "secret"})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	res, err := client.CheckBalance(context.Background())
	if err != nil {
		t.Fatalf("check balance failed: %v", err)
	}
	if res.Deposit != 12345.5 {
		t.Fatalf("unexpected deposit: %v", res.Deposit)
	}
}

func TestPriceListAndDepositRequests(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		invoke   func(*Client) error
		assert   func(t *testing.T, payload map[string]any)
		response string
	}{
		{
			name: "prepaid price list",
			path: priceListPath,
			invoke: func(client *Client) error {
				_, err := client.GetPrepaidPriceList(context.Background(), PriceListFilter{Code: "xld10", Category: "Pulsa"})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["cmd"] != "prepaid" {
					t.Fatalf("unexpected cmd: %v", payload["cmd"])
				}
				if payload["code"] != "xld10" {
					t.Fatalf("unexpected code: %v", payload["code"])
				}
				if payload["category"] != "Pulsa" {
					t.Fatalf("unexpected category: %v", payload["category"])
				}
			},
			response: `{"data":[{"product_name":"Xl 100.000","category":"Pulsa","brand":"XL","type":"Umum","seller_name":"PT. ABC","price":98000,"buyer_sku_code":"X100","buyer_product_status":true,"seller_product_status":true,"unlimited_stock":true,"stock":0,"multi":true,"start_cut_off":"23:45","end_cut_off":"00:15","desc":"Pulsa Xl Rp 100.000"}]}`,
		},
		{
			name: "deposit ticket",
			path: depositPath,
			invoke: func(client *Client) error {
				_, err := client.CreateDepositTicket(context.Background(), DepositRequest{Amount: 1000000, Bank: "BCA", OwnerName: "John Doe"})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["username"] != "demo-user" {
					t.Fatalf("unexpected username: %v", payload["username"])
				}
				if payload["amount"] != float64(1000000) {
					t.Fatalf("unexpected amount: %v", payload["amount"])
				}
				if payload["bank"] != "BCA" {
					t.Fatalf("unexpected bank: %v", payload["bank"])
				}
				if payload["owner_name"] != "John Doe" {
					t.Fatalf("unexpected owner_name: %v", payload["owner_name"])
				}
			},
			response: `{"data":{"rc":"00","bank":"BCA","payment_method":"Bank Transfer","account_no":"0123 4567 89","notes":"A6R5UPV","amount":1000001}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.path {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("failed to read body: %v", err)
				}

				var payload map[string]any
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatalf("failed to decode payload: %v", err)
				}
				tt.assert(t, payload)

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()

			client, err := New(Config{Username: "demo-user", APIKey: "secret"})
			if err != nil {
				t.Fatalf("failed to create client: %v", err)
			}

			if err := tt.invoke(client); err != nil {
				t.Fatalf("request failed: %v", err)
			}
		})
	}
}

func TestTransactionRequestsAndInquiryPLN(t *testing.T) {
	tests := []struct {
		name     string
		invoke   func(*Client) error
		assert   func(t *testing.T, payload map[string]any)
		response string
	}{
		{
			name: "topup",
			invoke: func(client *Client) error {
				_, err := client.Topup(context.Background(), TopupRequest{BuyerSKUCode: "xld25", CustomerNo: "087800001233", RefID: "some1d", Testing: true})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["buyer_sku_code"] != "xld25" {
					t.Fatalf("unexpected buyer_sku_code: %v", payload["buyer_sku_code"])
				}
				if payload["customer_no"] != "087800001233" {
					t.Fatalf("unexpected customer_no: %v", payload["customer_no"])
				}
				if payload["ref_id"] != "some1d" {
					t.Fatalf("unexpected ref_id: %v", payload["ref_id"])
				}
				if payload["testing"] != true {
					t.Fatalf("expected testing=true, got: %v", payload["testing"])
				}
			},
			response: `{"data":{"ref_id":"some1d","customer_no":"087800001233","buyer_sku_code":"xld25","message":"Transaksi Pending","status":"Pending","rc":"03","sn":"","buyer_last_saldo":100000,"price":25000}}`,
		},
		{
			name: "postpaid inquiry",
			invoke: func(client *Client) error {
				_, err := client.InquiryBill(context.Background(), PostpaidTransactionRequest{BuyerSKUCode: "pln", CustomerNo: "530000000001", RefID: "some1d", Testing: true})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["commands"] != "inq-pasca" {
					t.Fatalf("unexpected commands: %v", payload["commands"])
				}
				if payload["buyer_sku_code"] != "pln" {
					t.Fatalf("unexpected buyer_sku_code: %v", payload["buyer_sku_code"])
				}
			},
			response: `{"data":{"ref_id":"some1d","customer_no":"530000000001","customer_name":"Nama Pelanggan Pertama","buyer_sku_code":"pln","admin":2500,"message":"Transaksi Sukses","status":"Sukses","rc":"00","buyer_last_saldo":100000,"price":10000,"selling_price":11000,"desc":{"tarif":"R1","daya":1300,"lembar_tagihan":1,"detail":[{"periode":"201901","nilai_tagihan":"8000","admin":"2500","denda":"500"}]}}}`,
		},
		{
			name: "postpaid payment",
			invoke: func(client *Client) error {
				_, err := client.PayBill(context.Background(), PostpaidTransactionRequest{BuyerSKUCode: "pln", CustomerNo: "530000000001", RefID: "some1d"})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["commands"] != "pay-pasca" {
					t.Fatalf("unexpected commands: %v", payload["commands"])
				}
			},
			response: `{"data":{"ref_id":"some1d","customer_no":"530000000001","customer_name":"Nama Pelanggan Pertama","buyer_sku_code":"pln","admin":2500,"message":"Transaksi Sukses","status":"Sukses","rc":"00","sn":"S1234554321N","buyer_last_saldo":90000,"price":10000,"selling_price":11000}}`,
		},
		{
			name: "postpaid status",
			invoke: func(client *Client) error {
				_, err := client.CheckStatus(context.Background(), PostpaidTransactionRequest{BuyerSKUCode: "pln", CustomerNo: "530000000001", RefID: "some1d"})
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["commands"] != "status-pasca" {
					t.Fatalf("unexpected commands: %v", payload["commands"])
				}
			},
			response: `{"data":{"ref_id":"some1d","customer_no":"530000000001","buyer_sku_code":"pln","message":"Transaksi Pending","status":"Pending","rc":"03","buyer_last_saldo":100000,"price":10000}}`,
		},
		{
			name: "inquiry pln",
			invoke: func(client *Client) error {
				_, err := client.InquiryPLN(context.Background(), "1234554321")
				return err
			},
			assert: func(t *testing.T, payload map[string]any) {
				t.Helper()
				if payload["customer_no"] != "1234554321" {
					t.Fatalf("unexpected customer_no: %v", payload["customer_no"])
				}
				if payload["sign"] == "" {
					t.Fatal("sign should not be empty")
				}
			},
			response: `{"data":{"message":"Transaksi Sukses","status":"Sukses","rc":"00","customer_no":"1234554321","meter_no":"1234554321","subscriber_id":"523300817840","name":"DAVID","segment_power":"R1 /000001300"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != transactionPath && r.URL.Path != inquiryPLNPath {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}

				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("failed to read body: %v", err)
				}

				var payload map[string]any
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatalf("failed to decode payload: %v", err)
				}
				tt.assert(t, payload)

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()

			client, err := New(Config{Username: "demo-user", APIKey: "secret"})
			if err != nil {
				t.Fatalf("failed to create client: %v", err)
			}

			if err := tt.invoke(client); err != nil {
				t.Fatalf("request failed: %v", err)
			}
		})
	}
}

func TestValidateWebhookSignature(t *testing.T) {
	body := []byte(`{"data":{"ref_id":"30467470"}}`)
	secret := "somesecretvalue"
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write(body)
	signature := "sha1=" + hex.EncodeToString(mac.Sum(nil))

	client, err := New(Config{Username: "demo-user", APIKey: "secret", WebhookSecret: secret})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	if !client.ValidateWebhookSignature(body, signature) {
		t.Fatal("expected webhook signature to be valid")
	}

	if client.ValidateWebhookSignature(body, "sha1=badsignature") {
		t.Fatal("expected webhook signature to be invalid")
	}
}
