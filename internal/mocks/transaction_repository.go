package mocks

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/stretchr/testify/mock"
)

type TransactionRepository struct{ mock.Mock }

func (m *TransactionRepository) Create(ctx context.Context, t *domain.Transaction) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *TransactionRepository) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	args := m.Called(ctx, id)
	if v := args.Get(0); v != nil {
		return v.(*domain.Transaction), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *TransactionRepository) List(ctx context.Context, f repository.TransactionFilter, p repository.Pagination) ([]domain.Transaction, int64, error) {
	args := m.Called(ctx, f, p)
	if v := args.Get(0); v != nil {
		return v.([]domain.Transaction), args.Get(1).(int64), args.Error(2)
	}
	return nil, args.Get(1).(int64), args.Error(2)
}

func (m *TransactionRepository) SumExpenseByCategory(ctx context.Context, userID int64, month time.Time, currency string) (map[string]int64, int64, error) {
	args := m.Called(ctx, userID, month, currency)
	if v := args.Get(0); v != nil {
		return v.(map[string]int64), args.Get(1).(int64), args.Error(2)
	}
	return map[string]int64{}, args.Get(1).(int64), args.Error(2)
}

func (m *TransactionRepository) SumIncomeExpense(ctx context.Context, userID int64, month time.Time, currency string) (int64, int64, error) {
	args := m.Called(ctx, userID, month, currency)
	return args.Get(0).(int64), args.Get(1).(int64), args.Error(2)
}

func (m *TransactionRepository) SumExpenseForCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (int64, error) {
	args := m.Called(ctx, userID, month, category, currency)
	return args.Get(0).(int64), args.Error(1)
}
