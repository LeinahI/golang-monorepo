package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type RoleAdminHandler struct {
	svc *service.RoleAdminService
}

func NewRoleAdminHandler(svc *service.RoleAdminService) *RoleAdminHandler {
	return &RoleAdminHandler{svc: svc}
}

func (h *RoleAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	roles, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Roles retrieved.", roles)
}

func (h *RoleAdminHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateRoleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	role, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.Created(w, "Role created.", role)
}

func (h *RoleAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var in domain.UpdateRoleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	role, err := h.svc.Update(r.Context(), slug, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Role updated.", role)
}

func (h *RoleAdminHandler) Delete(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	if err := h.svc.Delete(r.Context(), slug); err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Role deleted.", nil)
}

func (h *RoleAdminHandler) UpdatePermissions(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var in domain.UpdateRolePermissionsInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	role, err := h.svc.UpdatePermissions(r.Context(), slug, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Role permissions updated.", role)
}
