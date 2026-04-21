package dto

type CommonGetAllPaymentMethodsQueryDTO struct {
	Search                  string `query:"search" validate:"omitempty,max=255"`
	Page                    *int   `query:"page" validate:"omitempty,min=1"`
	PageSize                *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField               string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name provider code fee_flat fee_percent payment_method_category_id"`
	SortDirection           string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive                *bool  `query:"is_active"`
	PaymentMethodCategoryID *int64 `query:"payment_method_category_id"`
	Provider                string `query:"provider" validate:"omitempty,oneof=manual duitku other"`
	BypassPagination        *bool  `query:"bypass_pagination"`
}

type DashboardCreatePaymentMethodDTO struct {
	Name                    string  `json:"name" validate:"required,min=3,max=255"`
	Image                   string  `json:"image" validate:"required,min=3,max=1000"`
	Provider                string  `json:"provider" validate:"required,oneof=manual duitku other"`
	Code                    string  `json:"code" validate:"required,min=1,max=100"`
	FeeFlat                 int     `json:"fee_flat" validate:"required,min=0"`
	FeePercent              float64 `json:"fee_percent" validate:"required,min=0,max=100"`
	PaymentMethodCategoryID int64   `json:"payment_method_category_id" validate:"required,min=1"`
}

type DashboardPatchPaymentMethodDTO struct {
	Name                    *string  `json:"name" validate:"omitempty,min=3,max=255"`
	Image                   *string  `json:"image" validate:"omitempty,min=3,max=1000"`
	Provider                *string  `json:"provider" validate:"omitempty,oneof=manual duitku other"`
	Code                    *string  `json:"code" validate:"omitempty,min=1,max=100"`
	FeeFlat                 *int     `json:"fee_flat" validate:"omitempty,min=0"`
	FeePercent              *float64 `json:"fee_percent" validate:"omitempty,min=0,max=100"`
	PaymentMethodCategoryID *int64   `json:"payment_method_category_id" validate:"omitempty,min=1"`
	IsActive                *bool    `json:"is_active"`
}

type CommonGetAllPaymentMethodCategoriesQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name sort_order"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreatePaymentMethodCategoryDTO struct {
	Name        string `json:"name" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required,min=3,max=500"`
	SortOrder   int    `json:"sort_order" validate:"required,min=0"`
}

type DashboardPatchPaymentMethodCategoryDTO struct {
	Name        *string `json:"name" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description" validate:"omitempty,min=3,max=500"`
	SortOrder   *int    `json:"sort_order" validate:"omitempty,min=0"`
	IsActive    *bool   `json:"is_active"`
}
