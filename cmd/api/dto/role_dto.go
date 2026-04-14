package dto

type DashboardGetManyRolesQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardCreateRoleDTO struct {
	Name        string   `json:"name" validate:"required,min=3,max=255"`
	Description string   `json:"description" validate:"required,max=1000"`
	Permissions []string `json:"permissions" validate:"omitempty,dive,required,min=1,max=255"`
}

type DashboardPatchRoleDTO struct {
	Name        *string   `json:"name" validate:"omitempty,min=3,max=255"`
	Description *string   `json:"description" validate:"omitempty,max=1000"`
	Permissions *[]string `json:"permissions" validate:"omitempty,dive,required,min=1,max=255"`
}
