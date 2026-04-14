package data

type Metadata struct {
	CurrentPage  int `json:"current_page,omitzero"`
	PageSize     int `json:"page_size,omitzero"`
	FirstPage    int `json:"first_page,omitzero"`
	LastPage     int `json:"last_page,omitzero"`
	TotalRecords int `json:"total_records,omitzero"`
}

func calculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}

	return Metadata{
		CurrentPage:  page,
		PageSize:     pageSize,
		FirstPage:    1,
		LastPage:     (totalRecords + pageSize - 1) / pageSize,
		TotalRecords: totalRecords,
	}
}

func calculateMetadataForQuery(totalRecords, page, pageSize int, bypassPagination bool) Metadata {
	if bypassPagination {
		if totalRecords == 0 {
			return Metadata{}
		}

		return Metadata{
			CurrentPage:  1,
			PageSize:     totalRecords,
			FirstPage:    1,
			LastPage:     1,
			TotalRecords: totalRecords,
		}
	}

	return calculateMetadata(totalRecords, page, pageSize)
}
