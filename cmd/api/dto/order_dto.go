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
	OrderPaymentMethod *struct {
		ID int64 `json:"id,omitempty" validate:"omitempty,gt=0"`
	} `json:"order_payment_method,omitempty" validate:"omitempty"`
	UseBalance   bool                 `json:"use_balance,omitempty"`
	TargetFields []PayloadTargetField `json:"target_fields" validate:"required,dive,required"`
}

type PayloadTargetField struct {
	ID        string `json:"id" validate:"omitempty,uuid4"`
	UserValue string `json:"user_value,omitempty" validate:"required"`
}

type CommonGetAllOrdersQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	BypassPagination *bool  `query:"bypass_pagination"`

	SortField     string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at invoice status"`
	SortDirection string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`

	IsActive *bool  `query:"is_active"`
	Status   string `query:"status" validate:"omitempty,oneof=pending processing success failed cancelled"`

	OrderProvider   string `query:"order_provider" validate:"omitempty,oneof=digiflazz manual"`
	PaymentProvider string `query:"payment_provider" validate:"omitempty,oneof=duitku manual other"`
	UserID          *int64 `query:"user_id" validate:"omitempty,gt=0"`
}

type FrontGetAllOwnOrdersQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	BypassPagination *bool  `query:"bypass_pagination"`

	SortField     string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at invoice status"`
	SortDirection string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`

	IsActive *bool  `query:"is_active"`
	Status   string `query:"status" validate:"omitempty,oneof=pending processing success failed cancelled"`
	Provider string `query:"provider" validate:"omitempty,oneof=digiflazz manual"`
}

type DashboardPatchOrderDTO struct {
	Status *string `json:"status" validate:"omitempty,oneof=pending processing success failed cancelled"`
	Note   *string `json:"note" validate:"omitempty,max=2000"`
}
