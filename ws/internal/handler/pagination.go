package handler

import (
	"golang-monorepo/internal/domain"
	"net/http"
	"strconv"
)

func parsePageParams(r *http.Request) domain.PageParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	return domain.NormalizePageParams(page, perPage)
}
