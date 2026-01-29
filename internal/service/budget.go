package service

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"gorm.io/gorm"
)

type BudgetService struct {
	budgets repository.BudgetRepository
	users   repository.UserRepository
}

func NewBudgetService(budgets repository.BudgetRepository, users repository.UserRepository) *BudgetService {
	return &BudgetService{budgets: budgets, users: users}
}

func (s *BudgetService) Upsert(ctx context.Context, requester *domain.User, b *domain.Budget) (*domain.Budget, error) {
	if requester.Role != domain.RoleAdmin {
		b.UserID = requester.ID
	}
	if b.UserID == 0 {
		b.UserID = requester.ID
	}
	if requester.Role != domain.RoleAdmin && b.UserID != requester.ID {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}

	if _, err := s.users.GetByID(ctx, b.UserID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "USER_NOT_FOUND", "user not found", map[string]any{"user_id": b.UserID})
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read user", nil)
	}

	if b.Category == "" {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "category is required", nil)
	}
	if b.LimitCents <= 0 {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "limit_cents must be > 0", nil)
	}
	if _, ok := allowedCurrencies[b.Currency]; !ok {
		return nil, ierrs.New(ierrs.KindInvalid, "INVALID_CURRENCY", "unsupported currency", map[string]any{"currency": b.Currency})
	}
	if b.Month.IsZero() {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "month is required", nil)
	}
	b.Month = MonthStart(b.Month)
	if b.Month.After(MonthStart(time.Now().UTC()).AddDate(0, 1, 0)) {
		return nil, ierrs.New(ierrs.KindInvalid, "INVALID_MONTH", "month is too far in the future", nil)
	}

	if err := s.budgets.Upsert(ctx, b); err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to upsert budget", nil)
	}
	return b, nil
}

func (s *BudgetService) GetByID(ctx context.Context, requester *domain.User, id int64) (*domain.Budget, error) {
	b, err := s.budgets.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "BUDGET_NOT_FOUND", "budget not found", nil)
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read budget", nil)
	}
	if requester.Role != domain.RoleAdmin && b.UserID != requester.ID {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	return b, nil
}

func (s *BudgetService) List(ctx context.Context, requester *domain.User, limit, offset int) ([]domain.Budget, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := s.budgets.List(ctx, requester.ID, repository.Pagination{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to list budgets", nil)
	}
	return items, total, nil
}
