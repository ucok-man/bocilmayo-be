package dto

type CreateTopupRequest struct {
	Amount             int `json:"amount" validate:"required,min=1"`
	TopupPaymentMethod struct {
		ID int64 `json:"id" validate:"required,gt=0"`
	} `json:"topup_payment_method" validate:"required"`
}

type FrontGetAllTopupsQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at invoice status"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	Status           string `query:"status" validate:"omitempty,oneof=pending success cancelled"`
	Provider         string `query:"provider" validate:"omitempty,oneof=manual duitku other"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardGetAllTopupsQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at invoice status"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	Status           string `query:"status" validate:"omitempty,oneof=pending success cancelled"`
	UserID           *int64 `query:"user_id" validate:"omitempty,gt=0"`
	Provider         string `query:"provider" validate:"omitempty,oneof=manual duitku other"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardPatchTopupDTO struct {
	Status *string `json:"status" validate:"omitempty,oneof=pending success cancelled"`
	Note   *string `json:"note" validate:"omitempty,max=2000"`
}
