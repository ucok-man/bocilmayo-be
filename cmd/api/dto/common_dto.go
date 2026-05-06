package dto

type TargetFieldDTO struct {
	ID            string                          `json:"id" validate:"omitempty,uuid4"`
	Type          string                          `json:"type" validate:"required,oneof=input select"`
	Label         string                          `json:"label" validate:"required,min=1,max=255"`
	Instruction   string                          `json:"instruction" validate:"max=1000"`
	Sparator      string                          `json:"separator,omitempty" validate:"max=50"`
	Validations   []string                        `json:"validations,omitempty" validate:"omitempty,dive,oneof=number_only text_only alphanumeric"`
	SelectOptions []DashboardTargetFieldOptionDTO `json:"select_options,omitempty" validate:"omitempty,dive,required"`
	UserValue     string                          `json:"user_value,omitempty" validate:"max=255"`
}

type CrossTargetFieldDTO struct {
	ID             string   `json:"id" validate:"omitempty,uuid4"`
	Description    string   `json:"description" validate:"required,min=1,max=255"`
	Validation     string   `json:"validation" validate:"required,oneof=mobile_legends_account"`
	TargetFieldIDs []string `json:"target_field_id" validate:"required,dive,required,uuid4"`
	Value          []string `json:"value,omitempty" validate:"omitempty"`
}
