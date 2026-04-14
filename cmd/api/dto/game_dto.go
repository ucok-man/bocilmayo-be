package dto

type DashboardCreateGameDTO struct {
	Name            string `json:"name" validate:"required,min=3,max=255"`
	Provider        string `json:"provider" validate:"required,min=3,max=255"`
	Description     string `json:"description" validate:"max=1000"`
	ImageLogo       string `json:"image_logo" validate:"required,url"`
	ImageBackground string `json:"image_background" validate:"required,url"`
	TargetFields    []struct {
		Type          string   `json:"type" validate:"required,oneof=input select"`
		Key           string   `json:"key" validate:"required,min=1,max=255"`
		Label         string   `json:"label" validate:"required,min=1,max=255"`
		Instruction   string   `json:"instruction" validate:"max=1000"`
		Validations   []string `json:"validations" validate:"dive,required,oneof=number_only text_only alphanumeric"`
		SelectOptions []struct {
			Value string `json:"value" validate:"required,min=1,max=255"`
			Label string `json:"label" validate:"required,min=1,max=255"`
		} `json:"select_options,omitempty"`
	} `json:"target_fields" validate:"dive,required"`
	GameCategoryIDs []int64 `json:"game_category_ids" validate:"dive,required"`
	GameGenreIDs    []int64 `json:"game_genre_ids" validate:"dive,required"`
}

type CommonGetAllGamesQueryDTO struct {
	Search           string `query:"search" validate:"omitempty,max=255"`
	Page             *int   `query:"page" validate:"omitempty,min=1"`
	PageSize         *int   `query:"page_size" validate:"omitempty,min=1,max=100"`
	SortField        string `query:"sort_field" validate:"omitempty,oneof=created_at updated_at name provider views_count orders_count"`
	SortDirection    string `query:"sort_direction" validate:"omitempty,oneof=asc desc ASC DESC"`
	IsActive         *bool  `query:"is_active"`
	GameCategoryID   *int64 `query:"game_category_id" validate:"omitempty,min=1"`
	GameGenreID      *int64 `query:"game_genre_id" validate:"omitempty,min=1"`
	BypassPagination *bool  `query:"bypass_pagination"`
}

type DashboardPatchGameDTO struct {
	Name            *string `json:"name,omitempty" validate:"omitempty,min=3,max=255"`
	Provider        *string `json:"provider,omitempty" validate:"omitempty,min=3,max=255"`
	Description     *string `json:"description,omitempty" validate:"omitempty,max=1000"`
	ImageLogo       *string `json:"image_logo,omitempty" validate:"omitempty,url"`
	ImageBackground *string `json:"image_background,omitempty" validate:"omitempty,url"`
	TargetFields    *[]struct {
		Type          string   `json:"type" validate:"required,oneof=input select"`
		Key           string   `json:"key" validate:"required,min=1,max=255"`
		Label         string   `json:"label" validate:"required,min=1,max=255"`
		Instruction   string   `json:"instruction" validate:"max=1000"`
		Validations   []string `json:"validations" validate:"dive,required,oneof=number_only text_only alphanumeric"`
		SelectOptions []struct {
			Value string `json:"value" validate:"required,min=1,max=255"`
			Label string `json:"label" validate:"required,min=1,max=255"`
		} `json:"select_options,omitempty"`
	} `json:"target_fields,omitempty" validate:"omitempty,dive,required"`
	GameCategoryIDs *[]int64 `json:"game_category_ids,omitempty" validate:"omitempty,dive,required"`
	GameGenreIDs    *[]int64 `json:"game_genre_ids,omitempty" validate:"omitempty,dive,required"`
}
