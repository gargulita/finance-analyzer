package middleware

import (
	"net/http"
	"strings"

	"github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"gorm.io/gorm"
)

func Auth(auth *service.AuthService, users repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" {
				WriteError(w, errors.New(errors.KindUnauth, "MISSING_TOKEN", "missing Authorization header", nil))
				return
			}
			parts := strings.SplitN(h, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				WriteError(w, errors.New(errors.KindUnauth, "INVALID_TOKEN", "invalid Authorization header", nil))
				return
			}
			claims, err := auth.ParseToken(parts[1])
			if err != nil {
				WriteError(w, err)
				return
			}
			u, err := users.GetByID(r.Context(), claims.UserID)
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					WriteError(w, errors.New(errors.KindUnauth, "USER_NOT_FOUND", "user not found", nil))
					return
				}
				WriteError(w, errors.New(errors.KindInternal, "DB_ERROR", "failed to load user", nil))
				return
			}
			ctx := WithUser(r.Context(), u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
