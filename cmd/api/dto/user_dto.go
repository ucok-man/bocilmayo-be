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
	Roles       *[]string `json:"roles" validate:"omitempty,dive,required,oneof=user superadmin"`
}
