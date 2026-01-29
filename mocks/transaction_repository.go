package mocks

import (
	context "context"

	domain "github.com/gargulitaaa/finance-analyzer/internal/domain"
	mock "github.com/stretchr/testify/mock"

	repository "github.com/gargulitaaa/finance-analyzer/internal/repository"

	time "time"
)

type TransactionRepository struct {
	mock.Mock
}

func (_m *TransactionRepository) Create(ctx context.Context, t *domain.Transaction) error {
	ret := _m.Called(ctx, t)

	if len(ret) == 0 {
		panic("no return value specified for Create")
	}

	var r0 error
	if rf, ok := ret.Get(0).(func(context.Context, *domain.Transaction) error); ok {
		r0 = rf(ctx, t)
	} else {
		r0 = ret.Error(0)
	}

	return r0
}

func (_m *TransactionRepository) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	ret := _m.Called(ctx, id)

	if len(ret) == 0 {
		panic("no return value specified for GetByID")
	}

	var r0 *domain.Transaction
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64) (*domain.Transaction, error)); ok {
		return rf(ctx, id)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64) *domain.Transaction); ok {
		r0 = rf(ctx, id)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).(*domain.Transaction)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64) error); ok {
		r1 = rf(ctx, id)
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func (_m *TransactionRepository) List(ctx context.Context, f repository.TransactionFilter, p repository.Pagination) ([]domain.Transaction, int64, error) {
	ret := _m.Called(ctx, f, p)

	if len(ret) == 0 {
		panic("no return value specified for List")
	}

	var r0 []domain.Transaction
	var r1 int64
	var r2 error
	if rf, ok := ret.Get(0).(func(context.Context, repository.TransactionFilter, repository.Pagination) ([]domain.Transaction, int64, error)); ok {
		return rf(ctx, f, p)
	}
	if rf, ok := ret.Get(0).(func(context.Context, repository.TransactionFilter, repository.Pagination) []domain.Transaction); ok {
		r0 = rf(ctx, f, p)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]domain.Transaction)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, repository.TransactionFilter, repository.Pagination) int64); ok {
		r1 = rf(ctx, f, p)
	} else {
		r1 = ret.Get(1).(int64)
	}

	if rf, ok := ret.Get(2).(func(context.Context, repository.TransactionFilter, repository.Pagination) error); ok {
		r2 = rf(ctx, f, p)
	} else {
		r2 = ret.Error(2)
	}

	return r0, r1, r2
}

func (_m *TransactionRepository) SumExpenseByCategory(ctx context.Context, userID int64, month time.Time, currency string) (map[string]int64, int64, error) {
	ret := _m.Called(ctx, userID, month, currency)

	if len(ret) == 0 {
		panic("no return value specified for SumExpenseByCategory")
	}

	var r0 map[string]int64
	var r1 int64
	var r2 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string) (map[string]int64, int64, error)); ok {
		return rf(ctx, userID, month, currency)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string) map[string]int64); ok {
		r0 = rf(ctx, userID, month, currency)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).(map[string]int64)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, time.Time, string) int64); ok {
		r1 = rf(ctx, userID, month, currency)
	} else {
		r1 = ret.Get(1).(int64)
	}

	if rf, ok := ret.Get(2).(func(context.Context, int64, time.Time, string) error); ok {
		r2 = rf(ctx, userID, month, currency)
	} else {
		r2 = ret.Error(2)
	}

	return r0, r1, r2
}

func (_m *TransactionRepository) SumExpenseForCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (int64, error) {
	ret := _m.Called(ctx, userID, month, category, currency)

	if len(ret) == 0 {
		panic("no return value specified for SumExpenseForCategory")
	}

	var r0 int64
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string, string) (int64, error)); ok {
		return rf(ctx, userID, month, category, currency)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string, string) int64); ok {
		r0 = rf(ctx, userID, month, category, currency)
	} else {
		r0 = ret.Get(0).(int64)
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, time.Time, string, string) error); ok {
		r1 = rf(ctx, userID, month, category, currency)
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func (_m *TransactionRepository) SumIncomeExpense(ctx context.Context, userID int64, month time.Time, currency string) (int64, int64, error) {
	ret := _m.Called(ctx, userID, month, currency)

	if len(ret) == 0 {
		panic("no return value specified for SumIncomeExpense")
	}

	var r0 int64
	var r1 int64
	var r2 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string) (int64, int64, error)); ok {
		return rf(ctx, userID, month, currency)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string) int64); ok {
		r0 = rf(ctx, userID, month, currency)
	} else {
		r0 = ret.Get(0).(int64)
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, time.Time, string) int64); ok {
		r1 = rf(ctx, userID, month, currency)
	} else {
		r1 = ret.Get(1).(int64)
	}

	if rf, ok := ret.Get(2).(func(context.Context, int64, time.Time, string) error); ok {
		r2 = rf(ctx, userID, month, currency)
	} else {
		r2 = ret.Error(2)
	}

	return r0, r1, r2
}


func NewTransactionRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *TransactionRepository {
	mock := &TransactionRepository{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
