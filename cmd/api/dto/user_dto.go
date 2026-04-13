package dto

type FrontPatchUserDTO struct {
	Username    *string `json:"username" validate:"omitempty,min=3,max=255"`
	Image       *string `json:"image" validate:"omitempty,url"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,number,min=5,max=15"`
	CountryCode *string `json:"country_code" validate:"omitempty,number,min=1,max=3"`
}
