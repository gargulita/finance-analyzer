package mocks

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/stretchr/testify/mock"
)

type BudgetRepository struct{ mock.Mock }

func (m *BudgetRepository) Upsert(ctx context.Context, b *domain.Budget) error {
	args := m.Called(ctx, b)
	return args.Error(0)
}

func (m *BudgetRepository) GetByID(ctx context.Context, id int64) (*domain.Budget, error) {
	args := m.Called(ctx, id)
	if v := args.Get(0); v != nil {
		return v.(*domain.Budget), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *BudgetRepository) GetByUserMonthCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (*domain.Budget, error) {
	args := m.Called(ctx, userID, month, category, currency)
	if v := args.Get(0); v != nil {
		return v.(*domain.Budget), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *BudgetRepository) List(ctx context.Context, userID int64, p repository.Pagination) ([]domain.Budget, int64, error) {
	args := m.Called(ctx, userID, p)
	if v := args.Get(0); v != nil {
		return v.([]domain.Budget), args.Get(1).(int64), args.Error(2)
	}
	return nil, args.Get(1).(int64), args.Error(2)
}
