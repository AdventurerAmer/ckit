package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/AdventurerAmer/ckit/errs"
)

type errorInfo struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type errorResponse struct {
	Error errorInfo `json:"error"`
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	status := getErrStatus(err)
	code := errs.GetCode(err)
	errInfo := errorInfo{
		Code:    code,
		Message: err.Error(),
	}
	var validationErr *errs.Validation
	if errors.As(err, &validationErr) {
		errInfo.Fields = validationErr.Fields
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed", "err", err)
		errInfo.Message = "internal server error"
	}
	writeError(w, status, errInfo)
}

func writeError(w http.ResponseWriter, status int, errInfo errorInfo) {
	// A struct of strings always encodes, so there's no error to handle.
	body, _ := json.Marshal(errorResponse{Error: errInfo})
	writeBody(w, status, body)
}

func getErrStatus(err error) int {
	var (
		validation *errs.Validation
		rule       *errs.Rule
	)
	switch {
	case errors.As(err, &validation):
		return http.StatusUnprocessableEntity
	case errors.As(err, &rule):
		return http.StatusUnprocessableEntity
	case errors.Is(err, errs.NotFound):
		return http.StatusNotFound
	case errors.Is(err, errs.Conflict):
		return http.StatusConflict
	case errors.Is(err, errs.Unauthenticated):
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}
