package domain

type PageParams struct {
	Page    int
	PerPage int
}

type PageMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedProducts struct {
	Items []Product `json:"items"`
	Meta  PageMeta  `json:"meta"`
}

func NormalizePageParams(page, perPage int) PageParams {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	if perPage > 100 {
		perPage = 100
	}
	return PageParams{Page: page, PerPage: perPage}
}

func NewPageMeta(params PageParams, total int) PageMeta {
	totalPages := 0
	if total > 0 {
		totalPages = (total + params.PerPage - 1) / params.PerPage
	}

	return PageMeta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}
}
