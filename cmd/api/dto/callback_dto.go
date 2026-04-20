package dto

type DuitkuCallbackRequest struct {
	MerchantCode     string `json:"merchantCode" form:"merchantCode" validate:"required,max=50"`
	Amount           string `json:"amount" form:"amount" validate:"required,numeric"`
	MerchantOrderID  string `json:"merchantOrderId" form:"merchantOrderId" validate:"required,max=50"`
	ProductDetail    string `json:"productDetail" form:"productDetail" validate:"omitempty,max=255"`
	AdditionalParam  string `json:"additionalParam" form:"additionalParam" validate:"omitempty,max=255"`
	PaymentCode      string `json:"paymentCode" form:"paymentCode" validate:"omitempty,max=2"`
	ResultCode       string `json:"resultCode" form:"resultCode" validate:"omitempty,oneof=00 01"`
	MerchantUserID   string `json:"merchantUserId" form:"merchantUserId" validate:"omitempty,max=255"`
	Reference        string `json:"reference" form:"reference" validate:"omitempty,max=255"`
	Signature        string `json:"signature" form:"signature" validate:"required,len=32,hexadecimal"`
	PublisherOrderID string `json:"publisherOrderId" form:"publisherOrderId" validate:"omitempty,max=255"`
	SPUserHash       string `json:"spUserHash" form:"spUserHash" validate:"omitempty,max=255"`
	SettlementDate   string `json:"settlementDate" form:"settlementDate" validate:"omitempty,max=10"`
	IssuerCode       string `json:"issuerCode" form:"issuerCode" validate:"omitempty,max=20"`
}
