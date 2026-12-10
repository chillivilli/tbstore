package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

type errorBody struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Fields  []domain.FieldError `json:"fields,omitempty"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

// writeJSON serialises v as an API response with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	// After headers are sent the only possible failure is a client
	// disconnect; there is nothing useful left to do.
	_ = enc.Encode(v)
}

// writeError emits the standard error envelope.
func writeError(w http.ResponseWriter, status int, code, message string, fields ...domain.FieldError) {
	writeJSON(w, status, errorResponse{
		Error: errorBody{Code: code, Message: message, Fields: fields},
	})
}

// writeDomainError maps domain errors onto HTTP statuses:
// validation -> 400, out of stock -> 409, not found -> 404, rest -> 500.
func writeDomainError(w http.ResponseWriter, err error) {
	var verr *domain.ValidationError
	if errors.As(err, &verr) {
		writeError(w, http.StatusBadRequest, "validation_error",
			"проверьте правильность заполнения полей", verr.Fields...)
		return
	}
	var oos *domain.OutOfStockError
	if errors.As(err, &oos) {
		writeError(w, http.StatusConflict, "out_of_stock",
			fmt.Sprintf("товар %s: запрошено %d, доступно %d", oos.ProductSlug, oos.Requested, oos.Available))
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "не найдено")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", "внутренняя ошибка сервера")
}
