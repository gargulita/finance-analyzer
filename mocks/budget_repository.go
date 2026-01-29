package mocks

import (
	context "context"

	domain "github.com/gargulitaaa/finance-analyzer/internal/domain"
	mock "github.com/stretchr/testify/mock"

	repository "github.com/gargulitaaa/finance-analyzer/internal/repository"

	time "time"
)

type BudgetRepository struct {
	mock.Mock
}

func (_m *BudgetRepository) GetByID(ctx context.Context, id int64) (*domain.Budget, error) {
	ret := _m.Called(ctx, id)

	if len(ret) == 0 {
		panic("no return value specified for GetByID")
	}

	var r0 *domain.Budget
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64) (*domain.Budget, error)); ok {
		return rf(ctx, id)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64) *domain.Budget); ok {
		r0 = rf(ctx, id)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).(*domain.Budget)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64) error); ok {
		r1 = rf(ctx, id)
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func (_m *BudgetRepository) GetByUserMonthCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (*domain.Budget, error) {
	ret := _m.Called(ctx, userID, month, category, currency)

	if len(ret) == 0 {
		panic("no return value specified for GetByUserMonthCategory")
	}

	var r0 *domain.Budget
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string, string) (*domain.Budget, error)); ok {
		return rf(ctx, userID, month, category, currency)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, time.Time, string, string) *domain.Budget); ok {
		r0 = rf(ctx, userID, month, category, currency)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).(*domain.Budget)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, time.Time, string, string) error); ok {
		r1 = rf(ctx, userID, month, category, currency)
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func (_m *BudgetRepository) List(ctx context.Context, userID int64, p repository.Pagination) ([]domain.Budget, int64, error) {
	ret := _m.Called(ctx, userID, p)

	if len(ret) == 0 {
		panic("no return value specified for List")
	}

	var r0 []domain.Budget
	var r1 int64
	var r2 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, repository.Pagination) ([]domain.Budget, int64, error)); ok {
		return rf(ctx, userID, p)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, repository.Pagination) []domain.Budget); ok {
		r0 = rf(ctx, userID, p)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]domain.Budget)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, repository.Pagination) int64); ok {
		r1 = rf(ctx, userID, p)
	} else {
		r1 = ret.Get(1).(int64)
	}

	if rf, ok := ret.Get(2).(func(context.Context, int64, repository.Pagination) error); ok {
		r2 = rf(ctx, userID, p)
	} else {
		r2 = ret.Error(2)
	}

	return r0, r1, r2
}

func (_m *BudgetRepository) Upsert(ctx context.Context, b *domain.Budget) error {
	ret := _m.Called(ctx, b)

	if len(ret) == 0 {
		panic("no return value specified for Upsert")
	}

	var r0 error
	if rf, ok := ret.Get(0).(func(context.Context, *domain.Budget) error); ok {
		r0 = rf(ctx, b)
	} else {
		r0 = ret.Error(0)
	}

	return r0
}

func NewBudgetRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *BudgetRepository {
	mock := &BudgetRepository{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
