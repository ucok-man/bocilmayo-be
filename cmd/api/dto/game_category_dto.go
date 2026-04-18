package dto

type CommonGetAllGameCategoriesQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name sort_order"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreateGameCategoryDTO struct {
	Name        string `json:"name" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required,max=1000"`
	SortOrder   int    `json:"sort_order" validate:"required,min=0"`
}

type DashboardPatchGameCategoryDTO struct {
	Name        *string `json:"name" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
	SortOrder   *int    `json:"sort_order" validate:"omitempty,min=0"`
}
