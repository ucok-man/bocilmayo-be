package dto

type DashboardGetManyPermissionsQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at code"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	BypassPagination *bool  `query:"bypass_pagination"`
}
