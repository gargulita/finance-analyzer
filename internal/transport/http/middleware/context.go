package middleware

import (
	"context"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
)

type ctxKey int

const (
	ctxUser ctxKey = iota
)

func WithUser(ctx context.Context, u *domain.User) context.Context {
	return context.WithValue(ctx, ctxUser, u)
}

func UserFromContext(ctx context.Context) (*domain.User, bool) {
	u, ok := ctx.Value(ctxUser).(*domain.User)
	return u, ok
}
