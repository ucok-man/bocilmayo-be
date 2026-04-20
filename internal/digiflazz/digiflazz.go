package digiflazz

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.digiflazz.com"

const (
	cekSaldoPath    = "/v1/cek-saldo"
	priceListPath   = "/v1/price-list"
	depositPath     = "/v1/deposit"
	transactionPath = "/v1/transaction"
	inquiryPLNPath  = "/v1/inquiry-pln"

	priceListCmdPre   = "prepaid"
	priceListCmdPasca = "pasca"
	depositCmdName    = "deposit"
	priceListSignText = "pricelist"
	commandInquiry    = "inq-pasca"
	commandPay        = "pay-pasca"
	commandStatus     = "status-pasca"
	webhookSHA1Prefix = "sha1="
)

type Client struct {
	username      string
	apiKey        string
	baseURL       string
	httpClient    *http.Client
	webhookSecret string
}

type Config struct {
	Username      string
	APIKey        string
	HTTPClient    *http.Client
	WebhookSecret string
}

func New(config Config) (*Client, error) {
	username := strings.TrimSpace(config.Username)
	if username == "" {
		return nil, fmt.Errorf("username is required")
	}

	apiKey := strings.TrimSpace(config.APIKey)
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}

	baseURL := DefaultBaseURL

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}

	return &Client{
		username:      username,
		apiKey:        apiKey,
		baseURL:       baseURL,
		httpClient:    httpClient,
		webhookSecret: strings.TrimSpace(config.WebhookSecret),
	}, nil
}

type ErrorResponse struct {
	HTTPStatus int
	Body       string
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("digiflazz request failed: http_status=%d body=%s", e.HTTPStatus, e.Body)
}

type ResponseEnvelope[T any] struct {
	Data T `json:"data"`
}

type CheckBalanceRequest struct {
	Cmd      string `json:"cmd"`
	Username string `json:"username"`
	Sign     string `json:"sign"`
}

type CheckBalanceResponse struct {
	Deposit float64 `json:"deposit"`
}

func (c *Client) CheckBalance(ctx context.Context) (*CheckBalanceResponse, error) {
	payload := CheckBalanceRequest{
		Cmd:      depositCmdName,
		Username: c.username,
		Sign:     c.SignForBalance(),
	}

	var result ResponseEnvelope[CheckBalanceResponse]
	if err := c.postJSON(ctx, cekSaldoPath, payload, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

type PriceListFilter struct {
	Code     string
	Category string
	Brand    string
	Type     string
}

type PriceListPrepaidRequest struct {
	Cmd      string `json:"cmd"`
	Username string `json:"username"`
	Code     string `json:"code,omitempty"`
	Category string `json:"category,omitempty"`
	Brand    string `json:"brand,omitempty"`
	Type     string `json:"type,omitempty"`
	Sign     string `json:"sign"`
}

type PriceListPrepaidItem struct {
	ProductName         string `json:"product_name"`
	Category            string `json:"category"`
	Brand               string `json:"brand"`
	Type                string `json:"type"`
	SellerName          string `json:"seller_name"`
	Price               int    `json:"price"`
	BuyerSKUCode        string `json:"buyer_sku_code"`
	BuyerProductStatus  bool   `json:"buyer_product_status"`
	SellerProductStatus bool   `json:"seller_product_status"`
	UnlimitedStock      bool   `json:"unlimited_stock"`
	Stock               any    `json:"stock"`
	Multi               bool   `json:"multi"`
	StartCutOff         string `json:"start_cut_off"`
	EndCutOff           string `json:"end_cut_off"`
	Desc                string `json:"desc"`
}

type PriceListPrepaidResponse struct {
	Data []PriceListPrepaidItem `json:"data"`
}

type PriceListPostpaidRequest struct {
	Cmd      string `json:"cmd"`
	Username string `json:"username"`
	Code     string `json:"code,omitempty"`
	Brand    string `json:"brand,omitempty"`
	Sign     string `json:"sign"`
}

type PriceListPostpaidItem struct {
	ProductName         string `json:"product_name"`
	Category            string `json:"category"`
	Brand               string `json:"brand"`
	SellerName          string `json:"seller_name"`
	Admin               int    `json:"admin"`
	Commission          int    `json:"commission"`
	BuyerSKUCode        string `json:"buyer_sku_code"`
	BuyerProductStatus  bool   `json:"buyer_product_status"`
	SellerProductStatus bool   `json:"seller_product_status"`
	Desc                string `json:"desc"`
}

type PriceListPostpaidResponse struct {
	Data []PriceListPostpaidItem `json:"data"`
}

func (c *Client) GetPrepaidPriceList(ctx context.Context, filter PriceListFilter) (*PriceListPrepaidResponse, error) {
	payload := PriceListPrepaidRequest{
		Cmd:      priceListCmdPre,
		Username: c.username,
		Code:     strings.TrimSpace(filter.Code),
		Category: strings.TrimSpace(filter.Category),
		Brand:    strings.TrimSpace(filter.Brand),
		Type:     strings.TrimSpace(filter.Type),
		Sign:     c.SignForPriceList(),
	}

	var result PriceListPrepaidResponse
	if err := c.postJSON(ctx, priceListPath, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) GetPostpaidPriceList(ctx context.Context, filter PriceListFilter) (*PriceListPostpaidResponse, error) {
	payload := PriceListPostpaidRequest{
		Cmd:      priceListCmdPasca,
		Username: c.username,
		Code:     strings.TrimSpace(filter.Code),
		Brand:    strings.TrimSpace(filter.Brand),
		Sign:     c.SignForPriceList(),
	}

	var result PriceListPostpaidResponse
	if err := c.postJSON(ctx, priceListPath, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type DepositRequest struct {
	Amount    int
	Bank      string
	OwnerName string
}

type DepositResponseData struct {
	RC            string `json:"rc"`
	Bank          string `json:"bank"`
	PaymentMethod string `json:"payment_method"`
	AccountNo     string `json:"account_no"`
	Notes         string `json:"notes"`
	Amount        int    `json:"amount"`
}

type DepositResponse struct {
	Data DepositResponseData `json:"data"`
}

func (c *Client) CreateDepositTicket(ctx context.Context, input DepositRequest) (*DepositResponse, error) {
	if input.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero")
	}

	payload := struct {
		Username  string `json:"username"`
		Amount    int    `json:"amount"`
		Bank      string `json:"bank"`
		OwnerName string `json:"owner_name"`
		Sign      string `json:"sign"`
	}{
		Username:  c.username,
		Amount:    input.Amount,
		Bank:      strings.TrimSpace(input.Bank),
		OwnerName: strings.TrimSpace(input.OwnerName),
		Sign:      c.SignForDeposit(),
	}

	var result DepositResponse
	if err := c.postJSON(ctx, depositPath, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

type TopupRequest struct {
	BuyerSKUCode string `json:"buyer_sku_code"`
	CustomerNo   string `json:"customer_no"`
	RefID        string `json:"ref_id"`
	Testing      bool   `json:"testing,omitempty"`
	MaxPrice     int    `json:"max_price,omitempty"`
	CbURL        string `json:"cb_url,omitempty"`
	AllowDot     bool   `json:"allow_dot,omitempty"`
}

type TransactionDetail struct {
	Periode      string `json:"periode,omitempty"`
	NilaiTagihan string `json:"nilai_tagihan,omitempty"`
	Admin        string `json:"admin,omitempty"`
	Denda        string `json:"denda,omitempty"`
	MeterAwal    string `json:"meter_awal,omitempty"`
	MeterAkhir   string `json:"meter_akhir,omitempty"`
	BiayaLain    string `json:"biaya_lain,omitempty"`
	NoRef        string `json:"no_ref,omitempty"`
	Usage        string `json:"usage,omitempty"`
}

type TransactionDesc struct {
	Tarif               string              `json:"tarif,omitempty"`
	Daya                int                 `json:"daya,omitempty"`
	LembarTagihan       int                 `json:"lembar_tagihan,omitempty"`
	Detail              []TransactionDetail `json:"detail,omitempty"`
	Alamat              string              `json:"alamat,omitempty"`
	JatuhTempo          string              `json:"jatuh_tempo,omitempty"`
	JumlahPeserta       string              `json:"jumlah_peserta,omitempty"`
	ItemName            string              `json:"item_name,omitempty"`
	NoRangka            string              `json:"no_rangka,omitempty"`
	NoPol               string              `json:"no_pol,omitempty"`
	Tenor               string              `json:"tenor,omitempty"`
	KodeIuran           string              `json:"kode_iuran,omitempty"`
	KodeProgram         string              `json:"kode_program,omitempty"`
	Jkk                 int                 `json:"jkk,omitempty"`
	Jkm                 int                 `json:"jkm,omitempty"`
	Jht                 int                 `json:"jht,omitempty"`
	Jpk                 int                 `json:"jpk,omitempty"`
	Jpn                 int                 `json:"jpn,omitempty"`
	KantorCabang        string              `json:"kantor_cabang,omitempty"`
	TglEfektif          string              `json:"tgl_efektif,omitempty"`
	TglExpired          string              `json:"tgl_expired,omitempty"`
	Transaksi           string              `json:"transaksi,omitempty"`
	NoRegistrasi        string              `json:"no_registrasi,omitempty"`
	TanggalRegistrasi   string              `json:"tanggal_registrasi,omitempty"`
	NomorIdentitas      string              `json:"nomor_identitas,omitempty"`
	NomorRangka         string              `json:"nomor_rangka,omitempty"`
	NomorMesin          string              `json:"nomor_mesin,omitempty"`
	NomorPolisi         string              `json:"nomor_polisi,omitempty"`
	MilikKenama         string              `json:"milik_kenama,omitempty"`
	MerekKb             string              `json:"merek_kb,omitempty"`
	ModelKb             string              `json:"model_kb,omitempty"`
	TahunBuatan         string              `json:"tahun_buatan,omitempty"`
	TglAkhirPajakBaru   string              `json:"tgl_akhir_pajak_baru,omitempty"`
	BiayaPokokBbn       string              `json:"biaya_pokok_bbn,omitempty"`
	BiayaPokokSwd       string              `json:"biaya_pokok_swd,omitempty"`
	BiayaPokokPkb       string              `json:"biaya_pokok_pkb,omitempty"`
	BiayaDendaSwd       string              `json:"biaya_denda_swd,omitempty"`
	BiayaDendaBbn       string              `json:"biaya_denda_bbn,omitempty"`
	BiayaDendaPkb       string              `json:"biaya_denda_pkb,omitempty"`
	BiayaAdminStnk      string              `json:"biaya_admin_stnk,omitempty"`
	BiayaAdminTnkb      string              `json:"biaya_admin_tnkb,omitempty"`
	BiayaParkirPokok    string              `json:"biaya_parkir_pokok,omitempty"`
	BiayaPajakProgresif string              `json:"biaya_pajak_progresif,omitempty"`
}

type TransactionResponse struct {
	RefID          string          `json:"ref_id"`
	CustomerNo     string          `json:"customer_no"`
	CustomerName   string          `json:"customer_name,omitempty"`
	BuyerSKUCode   string          `json:"buyer_sku_code"`
	Admin          int             `json:"admin,omitempty"`
	Message        string          `json:"message"`
	Status         string          `json:"status"`
	RC             string          `json:"rc"`
	Periodo        string          `json:"periode,omitempty"`
	SN             string          `json:"sn,omitempty"`
	BuyerLastSaldo float64         `json:"buyer_last_saldo,omitempty"`
	Price          int             `json:"price,omitempty"`
	SellingPrice   int             `json:"selling_price,omitempty"`
	Tele           string          `json:"tele,omitempty"`
	Wa             string          `json:"wa,omitempty"`
	Desc           TransactionDesc `json:"desc,omitempty"`
}

type postpaidRequest struct {
	Commands     string `json:"commands"`
	Username     string `json:"username"`
	BuyerSKUCode string `json:"buyer_sku_code"`
	CustomerNo   string `json:"customer_no"`
	RefID        string `json:"ref_id"`
	Testing      bool   `json:"testing,omitempty"`
	Year         *int   `json:"year,omitempty"`
	Sign         string `json:"sign"`
}

type PostpaidTransactionRequest struct {
	BuyerSKUCode string
	CustomerNo   string
	RefID        string
	Testing      bool
	Year         *int
}

func (c *Client) Topup(ctx context.Context, input TopupRequest) (*TransactionResponse, error) {
	if strings.TrimSpace(input.BuyerSKUCode) == "" {
		return nil, fmt.Errorf("buyer sku code is required")
	}
	if strings.TrimSpace(input.CustomerNo) == "" {
		return nil, fmt.Errorf("customer no is required")
	}
	if strings.TrimSpace(input.RefID) == "" {
		return nil, fmt.Errorf("ref id is required")
	}

	payload := struct {
		Username     string `json:"username"`
		BuyerSKUCode string `json:"buyer_sku_code"`
		CustomerNo   string `json:"customer_no"`
		RefID        string `json:"ref_id"`
		Testing      bool   `json:"testing,omitempty"`
		MaxPrice     int    `json:"max_price,omitempty"`
		CbURL        string `json:"cb_url,omitempty"`
		AllowDot     bool   `json:"allow_dot,omitempty"`
		Sign         string `json:"sign"`
	}{
		Username:     c.username,
		BuyerSKUCode: strings.TrimSpace(input.BuyerSKUCode),
		CustomerNo:   strings.TrimSpace(input.CustomerNo),
		RefID:        strings.TrimSpace(input.RefID),
		Testing:      input.Testing,
		MaxPrice:     input.MaxPrice,
		CbURL:        strings.TrimSpace(input.CbURL),
		AllowDot:     input.AllowDot,
		Sign:         c.SignForRefID(input.RefID),
	}

	var result ResponseEnvelope[TransactionResponse]
	if err := c.postJSON(ctx, transactionPath, payload, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

func (c *Client) InquiryBill(ctx context.Context, input PostpaidTransactionRequest) (*TransactionResponse, error) {
	return c.doPostpaidTransaction(ctx, commandInquiry, input)
}

func (c *Client) PayBill(ctx context.Context, input PostpaidTransactionRequest) (*TransactionResponse, error) {
	return c.doPostpaidTransaction(ctx, commandPay, input)
}

func (c *Client) CheckStatus(ctx context.Context, input PostpaidTransactionRequest) (*TransactionResponse, error) {
	return c.doPostpaidTransaction(ctx, commandStatus, input)
}

func (c *Client) doPostpaidTransaction(ctx context.Context, command string, input PostpaidTransactionRequest) (*TransactionResponse, error) {
	if strings.TrimSpace(input.BuyerSKUCode) == "" {
		return nil, fmt.Errorf("buyer sku code is required")
	}
	if strings.TrimSpace(input.CustomerNo) == "" {
		return nil, fmt.Errorf("customer no is required")
	}
	if strings.TrimSpace(input.RefID) == "" {
		return nil, fmt.Errorf("ref id is required")
	}

	payload := postpaidRequest{
		Commands:     command,
		Username:     c.username,
		BuyerSKUCode: strings.TrimSpace(input.BuyerSKUCode),
		CustomerNo:   strings.TrimSpace(input.CustomerNo),
		RefID:        strings.TrimSpace(input.RefID),
		Testing:      input.Testing,
		Year:         input.Year,
		Sign:         c.SignForRefID(input.RefID),
	}

	var result ResponseEnvelope[TransactionResponse]
	if err := c.postJSON(ctx, transactionPath, payload, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

type InquiryPLNRequest struct {
	Username   string `json:"username"`
	CustomerNo string `json:"customer_no"`
	Sign       string `json:"sign"`
}

type InquiryPLNResponse struct {
	Message      string `json:"message"`
	Status       string `json:"status"`
	RC           string `json:"rc"`
	CustomerNo   string `json:"customer_no"`
	MeterNo      string `json:"meter_no,omitempty"`
	SubscriberID string `json:"subscriber_id,omitempty"`
	Name         string `json:"name,omitempty"`
	SegmentPower string `json:"segment_power,omitempty"`
}

func (c *Client) InquiryPLN(ctx context.Context, customerNo string) (*InquiryPLNResponse, error) {
	customerNo = strings.TrimSpace(customerNo)
	if customerNo == "" {
		return nil, fmt.Errorf("customer no is required")
	}

	payload := InquiryPLNRequest{
		Username:   c.username,
		CustomerNo: customerNo,
		Sign:       c.SignForCustomerNo(customerNo),
	}

	var result ResponseEnvelope[InquiryPLNResponse]
	if err := c.postJSON(ctx, inquiryPLNPath, payload, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

func (c *Client) ValidateWebhookSignature(body []byte, signatureHeader string) bool {
	secret := strings.TrimSpace(c.webhookSecret)
	if secret == "" || len(body) == 0 {
		return false
	}

	signature := strings.TrimSpace(signatureHeader)
	if signature == "" {
		return false
	}
	if strings.HasPrefix(strings.ToLower(signature), webhookSHA1Prefix) {
		signature = strings.TrimPrefix(signature, webhookSHA1Prefix)
	}

	mac := hmac.New(sha1.New, []byte(secret))
	if _, err := mac.Write(body); err != nil {
		return false
	}

	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(expected)), []byte(strings.ToLower(signature)))
}

func (c *Client) SignForBalance() string {
	return md5Hex(c.username + c.apiKey + "depo")
}

func (c *Client) SignForPriceList() string {
	return md5Hex(c.username + c.apiKey + priceListSignText)
}

func (c *Client) SignForDeposit() string {
	return md5Hex(c.username + c.apiKey + depositCmdName)
}

func (c *Client) SignForRefID(refID string) string {
	return md5Hex(c.username + c.apiKey + strings.TrimSpace(refID))
}

func (c *Client) SignForCustomerNo(customerNo string) string {
	return md5Hex(c.username + c.apiKey + strings.TrimSpace(customerNo))
}

func md5Hex(input string) string {
	sum := md5.Sum([]byte(input))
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
		return &ErrorResponse{HTTPStatus: resp.StatusCode, Body: strings.TrimSpace(string(respBody))}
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
