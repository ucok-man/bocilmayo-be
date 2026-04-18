package dto

type CreateOrderRequest struct {
	OrderAccount struct {
		ID          int64  `json:"id,omitempty" validate:"omitempty,gt=0"`
		PhoneNumber string `json:"phone_number" validate:"required"`
		CountryCode string `json:"country_code" validate:"required,number"`
	} `json:"order_account" validate:"required"`
	OrderProduct struct {
		ID int64 `json:"id,omitempty" validate:"required,gt=0"`
	} `json:"order_product" validate:"required"`
	OrderPaymentMethod struct {
		ID int64 `json:"id,omitempty" validate:"required,gt=0"`
	} `json:"order_payment_method" validate:"required"`
	TargetFields []PayloadTargetField `json:"target_fields" validate:"required,dive,required"`
}

type PayloadTargetField struct {
	ID        string `json:"id" validate:"omitempty,uuid4"`
	UserValue string `json:"user_value,omitempty" validate:"required"`
}
