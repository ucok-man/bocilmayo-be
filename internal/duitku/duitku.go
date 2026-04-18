package duitku

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	SandboxBaseURL    = "https://sandbox.duitku.com"
	ProductionBaseURL = "https://passport.duitku.com"

	getPaymentMethodPath = "/webapi/api/merchant/paymentmethod/getpaymentmethod"
	inquiryPath          = "/webapi/api/merchant/v2/inquiry"
	transactionStatus    = "/webapi/api/merchant/transactionStatus"
)

type Client struct {
	merchantCode string
	apiKey       string
	baseURL      string
	httpClient   *http.Client
}

type Config struct {
	MerchantCode string
	APIKey       string
	BaseURL      string
	HTTPClient   *http.Client
}

func New(config Config) (*Client, error) {
	merchantCode := strings.TrimSpace(config.MerchantCode)
	if merchantCode == "" {
		return nil, fmt.Errorf("merchant code is required")
	}

	apiKey := strings.TrimSpace(config.APIKey)
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}

	baseURL := strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	if baseURL == "" {
		baseURL = SandboxBaseURL
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}

	return &Client{
		merchantCode: merchantCode,
		apiKey:       apiKey,
		baseURL:      baseURL,
		httpClient:   httpClient,
	}, nil
}

type ErrorResponse struct {
	HTTPStatus int
	Body       string
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("duitku request failed: http_status=%d body=%s", e.HTTPStatus, e.Body)
}

type GetPaymentMethodsRequest struct {
	Amount   int
	DateTime time.Time
}

type GetPaymentMethodsResponse struct {
	PaymentFee      []PaymentFee `json:"paymentFee"`
	ResponseCode    string       `json:"responseCode"`
	ResponseMessage string       `json:"responseMessage"`
}

type PaymentFee struct {
	PaymentMethod string `json:"paymentMethod"`
	PaymentName   string `json:"paymentName"`
	PaymentImage  string `json:"paymentImage"`
	TotalFee      string `json:"totalFee"`
}

type getPaymentMethodsPayload struct {
	MerchantCode string `json:"merchantcode"`
	Amount       int    `json:"amount"`
	DateTime     string `json:"datetime"`
	Signature    string `json:"signature"`
}

func (c *Client) GetPaymentMethods(ctx context.Context, input GetPaymentMethodsRequest) (*GetPaymentMethodsResponse, error) {
	if input.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero")
	}

	dateTime := input.DateTime
	if dateTime.IsZero() {
		dateTime = time.Now()
	}

	formattedDateTime := dateTime.Format("2006-01-02 15:04:05")
	payload := getPaymentMethodsPayload{
		MerchantCode: c.merchantCode,
		Amount:       input.Amount,
		DateTime:     formattedDateTime,
		Signature:    c.PaymentMethodSignature(input.Amount, formattedDateTime),
	}

	var result GetPaymentMethodsResponse
	if err := c.postJSON(ctx, getPaymentMethodPath, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type CreateTransactionRequest struct {
	PaymentAmount    int               `json:"paymentAmount"`
	PaymentMethod    string            `json:"paymentMethod"`
	MerchantOrderID  string            `json:"merchantOrderId"`
	ProductDetails   string            `json:"productDetails"`
	Email            string            `json:"email"`
	AdditionalParam  string            `json:"additionalParam,omitempty"`
	MerchantUserInfo string            `json:"merchantUserInfo,omitempty"`
	CustomerVAName   string            `json:"customerVaName"`
	PhoneNumber      string            `json:"phoneNumber,omitempty"`
	ItemDetails      []ItemDetail      `json:"itemDetails,omitempty"`
	CustomerDetail   *CustomerDetail   `json:"customerDetail,omitempty"`
	CallbackURL      string            `json:"callbackUrl"`
	ReturnURL        string            `json:"returnUrl"`
	ExpiryPeriod     int               `json:"expiryPeriod,omitempty"`
	AccountLink      *AccountLink      `json:"accountLink,omitempty"`
	CreditCardDetail *CreditCardDetail `json:"creditCardDetail,omitempty"`
}

type ItemDetail struct {
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
}

type CustomerDetail struct {
	FirstName       string   `json:"firstName,omitempty"`
	LastName        string   `json:"lastName,omitempty"`
	Email           string   `json:"email,omitempty"`
	PhoneNumber     string   `json:"phoneNumber,omitempty"`
	BillingAddress  *Address `json:"billingAddress,omitempty"`
	ShippingAddress *Address `json:"shippingAddress,omitempty"`
}

type Address struct {
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Address     string `json:"address,omitempty"`
	City        string `json:"city,omitempty"`
	PostalCode  string `json:"postalCode,omitempty"`
	Phone       string `json:"phone,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
}

type AccountLink struct {
	CredentialCode string             `json:"credentialCode"`
	OVO            *OVOAccountLink    `json:"ovo,omitempty"`
	Shopee         *ShopeeAccountLink `json:"shopee,omitempty"`
}

type OVOAccountLink struct {
	PaymentDetails []OVOPaymentDetail `json:"paymentDetails"`
}

type OVOPaymentDetail struct {
	PaymentType string `json:"paymentType"`
	Amount      int    `json:"amount"`
}

type ShopeeAccountLink struct {
	PromoIDs string `json:"promo_ids,omitempty"`
	UseCoin  bool   `json:"useCoin"`
}

type CreditCardDetail struct {
	Acquirer     string   `json:"acquirer,omitempty"`
	BinWhitelist []string `json:"binWhitelist,omitempty"`
}

type createTransactionPayload struct {
	MerchantCode string `json:"merchantCode"`
	Signature    string `json:"signature"`
	CreateTransactionRequest
}

type CreateTransactionResponse struct {
	MerchantCode  string `json:"merchantCode"`
	Reference     string `json:"reference"`
	PaymentURL    string `json:"paymentUrl"`
	VANumber      string `json:"vaNumber"`
	QRString      string `json:"qrString"`
	AppURL        string `json:"appUrl"`
	Amount        string `json:"amount"`
	StatusCode    string `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
}

func (r *CreateTransactionResponse) UnmarshalJSON(data []byte) error {
	type alias CreateTransactionResponse
	tmp := struct {
		alias
		AppURLLegacy string `json:"AppUrl"`
	}{
		alias: alias(*r),
	}

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*r = CreateTransactionResponse(tmp.alias)
	if r.AppURL == "" {
		r.AppURL = strings.TrimSpace(tmp.AppURLLegacy)
	}

	return nil
}

func (c *Client) CreateTransaction(ctx context.Context, input CreateTransactionRequest) (*CreateTransactionResponse, error) {
	if input.PaymentAmount <= 0 {
		return nil, fmt.Errorf("payment amount must be greater than zero")
	}
	if strings.TrimSpace(input.MerchantOrderID) == "" {
		return nil, fmt.Errorf("merchant order id is required")
	}
	if strings.TrimSpace(input.PaymentMethod) == "" {
		return nil, fmt.Errorf("payment method is required")
	}

	payload := createTransactionPayload{
		MerchantCode:             c.merchantCode,
		CreateTransactionRequest: input,
		Signature:                c.TransactionSignature(input.MerchantOrderID, input.PaymentAmount),
	}

	var result CreateTransactionResponse
	if err := c.postJSON(ctx, inquiryPath, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type CheckTransactionResponse struct {
	MerchantOrderID string `json:"merchantOrderId"`
	Reference       string `json:"reference"`
	Amount          string `json:"amount"`
	Fee             string `json:"fee"`
	StatusCode      string `json:"statusCode"`
	StatusMessage   string `json:"statusMessage"`
}

type checkTransactionPayload struct {
	MerchantCode    string `json:"merchantCode"`
	MerchantOrderID string `json:"merchantOrderId"`
	Signature       string `json:"signature"`
}

func (c *Client) CheckTransaction(ctx context.Context, merchantOrderID string) (*CheckTransactionResponse, error) {
	orderID := strings.TrimSpace(merchantOrderID)
	if orderID == "" {
		return nil, fmt.Errorf("merchant order id is required")
	}

	payload := checkTransactionPayload{
		MerchantCode:    c.merchantCode,
		MerchantOrderID: orderID,
		Signature:       c.CheckTransactionSignature(orderID),
	}

	var result CheckTransactionResponse
	if err := c.postJSON(ctx, transactionStatus, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type CallbackPayload struct {
	MerchantCode     string `json:"merchantCode" form:"merchantCode"`
	Amount           string `json:"amount" form:"amount"`
	MerchantOrderID  string `json:"merchantOrderId" form:"merchantOrderId"`
	ProductDetail    string `json:"productDetail" form:"productDetail"`
	AdditionalParam  string `json:"additionalParam" form:"additionalParam"`
	PaymentCode      string `json:"paymentCode" form:"paymentCode"`
	ResultCode       string `json:"resultCode" form:"resultCode"`
	MerchantUserID   string `json:"merchantUserId" form:"merchantUserId"`
	Reference        string `json:"reference" form:"reference"`
	Signature        string `json:"signature" form:"signature"`
	PublisherOrderID string `json:"publisherOrderId" form:"publisherOrderId"`
	SPUserHash       string `json:"spUserHash" form:"spUserHash"`
	SettlementDate   string `json:"settlementDate" form:"settlementDate"`
	IssuerCode       string `json:"issuerCode" form:"issuerCode"`
}

func (c *Client) ValidateCallbackSignature(input CallbackPayload) bool {
	if strings.TrimSpace(input.MerchantCode) == "" || strings.TrimSpace(input.Amount) == "" || strings.TrimSpace(input.MerchantOrderID) == "" || strings.TrimSpace(input.Signature) == "" {
		return false
	}

	if !strings.EqualFold(strings.TrimSpace(input.MerchantCode), c.merchantCode) {
		return false
	}

	expected := c.CallbackSignature(input.Amount, input.MerchantOrderID)
	return strings.EqualFold(expected, strings.TrimSpace(input.Signature))
}

func (c *Client) TransactionSignature(merchantOrderID string, paymentAmount int) string {
	base := c.merchantCode + strings.TrimSpace(merchantOrderID) + fmt.Sprintf("%d", paymentAmount) + c.apiKey
	sum := md5.Sum([]byte(base))
	return hex.EncodeToString(sum[:])
}

func (c *Client) CheckTransactionSignature(merchantOrderID string) string {
	base := c.merchantCode + strings.TrimSpace(merchantOrderID) + c.apiKey
	sum := md5.Sum([]byte(base))
	return hex.EncodeToString(sum[:])
}

func (c *Client) CallbackSignature(amount string, merchantOrderID string) string {
	base := c.merchantCode + strings.TrimSpace(amount) + strings.TrimSpace(merchantOrderID) + c.apiKey
	sum := md5.Sum([]byte(base))
	return hex.EncodeToString(sum[:])
}

func (c *Client) PaymentMethodSignature(amount int, dateTime string) string {
	base := c.merchantCode + fmt.Sprintf("%d", amount) + dateTime + c.apiKey
	sum := sha256.Sum256([]byte(base))
	return hex.EncodeToString(sum[:])
}

func (c *Client) postJSON(ctx context.Context, path string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &ErrorResponse{
			HTTPStatus: resp.StatusCode,
			Body:       strings.TrimSpace(string(respBody)),
		}
	}

	if out == nil {
		return nil
	}

	if len(respBody) == 0 {
		return fmt.Errorf("empty response body")
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}
