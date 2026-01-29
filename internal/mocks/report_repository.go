package mocks

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/stretchr/testify/mock"
)

type ReportRepository struct{ mock.Mock }

func (m *ReportRepository) Upsert(ctx context.Context, r *domain.Report) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *ReportRepository) GetByID(ctx context.Context, id int64) (*domain.Report, error) {
	args := m.Called(ctx, id)
	if v := args.Get(0); v != nil {
		return v.(*domain.Report), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *ReportRepository) List(ctx context.Context, userID int64, month *time.Time, p repository.Pagination) ([]domain.Report, int64, error) {
	args := m.Called(ctx, userID, month, p)
	if v := args.Get(0); v != nil {
		return v.([]domain.Report), args.Get(1).(int64), args.Error(2)
	}
	return nil, args.Get(1).(int64), args.Error(2)
}
