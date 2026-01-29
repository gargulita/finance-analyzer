package errors

import "net/http"

type Kind string

const (
	KindInvalid   Kind = "invalid"   // 400/422
	KindUnauth    Kind = "unauth"    // 401
	KindForbidden Kind = "forbidden" // 403
	KindNotFound  Kind = "not_found" // 404
	KindConflict  Kind = "conflict"  // 409
	KindInternal  Kind = "internal"  // 500
)

type AppError struct {
	Kind    Kind              `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]any    `json:"details,omitempty"`
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

func StatusForKind(k Kind) int {
	switch k {
	case KindInvalid:
		return http.StatusUnprocessableEntity
	case KindUnauth:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func New(k Kind, code, msg string, details map[string]any) *AppError {
	return &AppError{Kind: k, Code: code, Message: msg, Details: details}
}
