package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/gargulitaaa/finance-analyzer/internal/errors"
)

type errorEnvelope struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func WriteError(w http.ResponseWriter, err error) {
	app, ok := err.(*errors.AppError)
	if !ok {
		app = errors.New(errors.KindInternal, "INTERNAL", "internal error", nil)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errors.StatusForKind(app.Kind))
	_ = json.NewEncoder(w).Encode(errorEnvelope{Code: app.Code, Message: app.Message, Details: app.Details})
}
