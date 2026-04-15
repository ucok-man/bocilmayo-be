package dto

type CommonGetAllProductsQueryDTO struct {
	Search            string `query:"search" validate:"omitempty,max=255"`
	Page              *int   `query:"page" validate:"omitempty,min=1"`
	PageSize          *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField         string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name sku provider_id price_non_member price_member game_id product_category_id"`
	SortDirection     string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive          *bool  `query:"is_active"`
	GameID            *int64 `query:"game_id"`
	ProviderID        *int64 `query:"provider_id"`
	ProductCategoryID *int64 `query:"product_category_id"`
	BypassPagination  *bool  `query:"bypass_pagination"`
}

type DashboardCreateProductDTO struct {
	Name              string `json:"name" validate:"required,min=3,max=255"`
	SKU               string `json:"sku" validate:"required,min=3,max=100"`
	Icon              string `json:"icon" validate:"required,min=3,max=1000"`
	PriceNonMember    int    `json:"price_non_member" validate:"required,min=0"`
	PriceMember       int    `json:"price_member" validate:"required,min=0"`
	ProviderID        int64  `json:"provider_id" validate:"required,min=1"`
	GameID            int64  `json:"game_id" validate:"required,min=1"`
	ProductCategoryID int64  `json:"product_category_id" validate:"required,min=1"`
}

type DashboardPatchProductDTO struct {
	Name              *string `json:"name" validate:"omitempty,min=3,max=255"`
	SKU               *string `json:"sku" validate:"omitempty,min=3,max=100"`
	Icon              *string `json:"icon" validate:"omitempty,min=3,max=1000"`
	PriceNonMember    *int    `json:"price_non_member" validate:"omitempty,min=0"`
	PriceMember       *int    `json:"price_member" validate:"omitempty,min=0"`
	ProviderID        *int64  `json:"provider_id" validate:"omitempty,min=1"`
	GameID            *int64  `json:"game_id" validate:"omitempty,min=1"`
	ProductCategoryID *int64  `json:"product_category_id" validate:"omitempty,min=1"`
}
