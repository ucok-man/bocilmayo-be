package dto

type CommonRemoveGameImageDTO struct {
	URL string `json:"url" validate:"required,url"`
}
