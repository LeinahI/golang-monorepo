package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type UserAdminHandler struct {
	svc *service.UserAdminService
}

func NewUserAdminHandler(svc *service.UserAdminService) *UserAdminHandler {
	return &UserAdminHandler{svc: svc}
}

func (h *UserAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Users retrieved.", users)
}

func (h *UserAdminHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateAdminUserInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	user, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.Created(w, "User created.", user)
}

func (h *UserAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	targetUUID := r.PathValue("id")

	var in domain.UpdateAdminUserInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	user, err := h.svc.Update(r.Context(), targetUUID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "User updated.", user)
}

func (h *UserAdminHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	targetUUID := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), claims.UserID, targetUUID); err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "User deleted.", nil)
}
