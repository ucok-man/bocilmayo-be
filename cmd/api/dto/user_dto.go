package dto

type FrontPatchUserDTO struct {
	Username    *string `json:"username" validate:"omitempty,min=3,max=255"`
	Image       *string `json:"image" validate:"omitempty,url"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,number,min=5,max=15"`
	CountryCode *string `json:"country_code" validate:"omitempty,number,min=1,max=3"`
}

type DashboardPatchUserDTO struct {
	Username    *string   `json:"username" validate:"omitempty,min=3,max=255"`
	Image       *string   `json:"image" validate:"omitempty,url"`
	PhoneNumber *string   `json:"phone_number" validate:"omitempty,number,min=5,max=15"`
	CountryCode *string   `json:"country_code" validate:"omitempty,number,min=1,max=3"`
	Password    *string   `json:"password" validate:"omitempty,min=8,max=72,containsany=!@#$%^&*()_+-=[]{}.<>?/,containsany=0123456789,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	Roles       *[]string `json:"roles" validate:"omitempty,dive,required,min=1,max=50"`
	Verified    *bool     `json:"verified"`
	Balance     *int64    `json:"balance" validate:"omitempty,min=0"`
}

type DashboardCreateUserDTO struct {
	Username    string   `json:"username" validate:"required,min=3,max=255"`
	Image       string   `json:"image" validate:"omitempty,url"`
	PhoneNumber string   `json:"phone_number" validate:"required,number,min=5,max=15"`
	CountryCode string   `json:"country_code" validate:"required,number,min=1,max=3"`
	Password    string   `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*()_+-=[]{}.<>?/,containsany=0123456789,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	Verified    *bool    `json:"verified"`
	Balance     *int64   `json:"balance" validate:"omitempty,min=0"`
	Roles       []string `json:"roles" validate:"required,dive,required,min=1,max=50"`
}

type DashboardGetManyUsersQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at username phone_number country_code"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	Verified         *bool  `query:"verified"`
	Role             string `query:"role" validate:"omitempty,min=1,max=50"`
	BypassPagination *bool  `query:"bypass_pagination"`
}
