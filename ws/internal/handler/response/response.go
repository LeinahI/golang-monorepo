package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-monorepo/internal/domain"
)

type Envelope struct {
	Success bool                `json:"success"`
	Message string              `json:"message"`
	Data    any                 `json:"data"`
	Errors  map[string][]string `json:"errors"`
}

func JSON(w http.ResponseWriter, status int, env Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

func OK(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

func Created(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

func Fail(w http.ResponseWriter, status int, message string, fieldErrors map[string][]string) {
	JSON(w, status, Envelope{
		Success: false,
		Message: message,
		Data:    nil,
		Errors:  fieldErrors,
	})
}

// FromError maps domain/service errors to HTTP responses.
func FromError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		Fail(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		Fail(w, http.StatusConflict, "A product with this slug already exists.", map[string][]string{
			"slug": {"must be unique"},
		})
	case errors.Is(err, domain.ErrInvalid):
		Fail(w, http.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, domain.ErrUnauthorized):
		Fail(w, http.StatusUnauthorized, err.Error(), nil)
	case errors.Is(err, domain.ErrForbidden):
		Fail(w, http.StatusForbidden, err.Error(), nil)
	default:
		Fail(w, http.StatusInternalServerError, "Internal server error.", nil)
	}
}
