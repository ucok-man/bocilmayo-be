package dto

type DashboardUpsertLegalDocumentDTO struct {
	Content string `json:"content" validate:"required,min=1,max=100000"`
}
