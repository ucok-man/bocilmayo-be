package dto

type FrontGetManyFaqsQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at question sort_order"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	CategoryID       *int64 `query:"category_id" validate:"omitempty,min=1"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreateFAQDTO struct {
	Question   string `json:"question" validate:"required,min=3,max=500"`
	Answer     string `json:"answer" validate:"required,min=1"`
	SortOrder  string `json:"sort_order" validate:"required,number,max=50"`
	CategoryID *int64 `json:"category_id" validate:"omitempty,min=1"`
}

type DashboardPatchFAQDTO struct {
	Question   *string `json:"question" validate:"omitempty,min=3,max=500"`
	Answer     *string `json:"answer" validate:"omitempty,min=1"`
	SortOrder  *string `json:"sort_order" validate:"omitempty,number,max=50"`
	CategoryID *int64  `json:"category_id" validate:"omitempty,min=1"`
}

type CommonGetAllFAQCategoriesQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name sort_order"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreateFAQCategoryDTO struct {
	Name        string `json:"name" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"omitempty,max=500"`
	SortOrder   string `json:"sort_order" validate:"required,number,max=50"`
}

type DashboardPatchFAQCategoryDTO struct {
	Name        *string `json:"name" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	SortOrder   *string `json:"sort_order" validate:"omitempty,number,max=50"`
	IsActive    *bool   `json:"is_active"`
}
