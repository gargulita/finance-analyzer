package mocks

import (
	context "context"

	domain "github.com/gargulitaaa/finance-analyzer/internal/domain"
	mock "github.com/stretchr/testify/mock"

	repository "github.com/gargulitaaa/finance-analyzer/internal/repository"

	time "time"
)

type ReportRepository struct {
	mock.Mock
}

func (_m *ReportRepository) GetByID(ctx context.Context, id int64) (*domain.Report, error) {
	ret := _m.Called(ctx, id)

	if len(ret) == 0 {
		panic("no return value specified for GetByID")
	}

	var r0 *domain.Report
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64) (*domain.Report, error)); ok {
		return rf(ctx, id)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64) *domain.Report); ok {
		r0 = rf(ctx, id)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).(*domain.Report)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64) error); ok {
		r1 = rf(ctx, id)
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

func (_m *ReportRepository) List(ctx context.Context, userID int64, month *time.Time, p repository.Pagination) ([]domain.Report, int64, error) {
	ret := _m.Called(ctx, userID, month, p)

	if len(ret) == 0 {
		panic("no return value specified for List")
	}

	var r0 []domain.Report
	var r1 int64
	var r2 error
	if rf, ok := ret.Get(0).(func(context.Context, int64, *time.Time, repository.Pagination) ([]domain.Report, int64, error)); ok {
		return rf(ctx, userID, month, p)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64, *time.Time, repository.Pagination) []domain.Report); ok {
		r0 = rf(ctx, userID, month, p)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]domain.Report)
		}
	}

	if rf, ok := ret.Get(1).(func(context.Context, int64, *time.Time, repository.Pagination) int64); ok {
		r1 = rf(ctx, userID, month, p)
	} else {
		r1 = ret.Get(1).(int64)
	}

	if rf, ok := ret.Get(2).(func(context.Context, int64, *time.Time, repository.Pagination) error); ok {
		r2 = rf(ctx, userID, month, p)
	} else {
		r2 = ret.Error(2)
	}

	return r0, r1, r2
}

func (_m *ReportRepository) Upsert(ctx context.Context, r *domain.Report) error {
	ret := _m.Called(ctx, r)

	if len(ret) == 0 {
		panic("no return value specified for Upsert")
	}

	var r0 error
	if rf, ok := ret.Get(0).(func(context.Context, *domain.Report) error); ok {
		r0 = rf(ctx, r)
	} else {
		r0 = ret.Error(0)
	}

	return r0
}

func NewReportRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *ReportRepository {
	mock := &ReportRepository{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
