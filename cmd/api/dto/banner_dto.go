package dto

type DashboardGetManyBannersQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at title"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreateBannerDTO struct {
	Title    string `json:"title" validate:"required,min=3,max=255"`
	ImageURL string `json:"image_url" validate:"required,url,max=255"`
}

type DashboardPatchBannerDTO struct {
	Title    *string `json:"title" validate:"omitempty,min=3,max=255"`
	ImageURL *string `json:"image_url" validate:"omitempty,url,max=255"`
}
