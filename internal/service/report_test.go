package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
)

func TestReportService_GetByID_AllowsAnalyst(t *testing.T) {
	ctx := context.Background()
	uRepo := &mocks.UserRepository{}
	txRepo := &mocks.TransactionRepository{}
	repRepo := &mocks.ReportRepository{}

	svc := service.NewReportService(uRepo, txRepo, repRepo, nil, "RUB")
	rep := &domain.Report{ID: 55, UserID: 2, Month: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	repRepo.On("GetByID", ctx, int64(55)).Return(rep, nil)

	got, err := svc.GetByID(ctx, &domain.User{ID: 1, Role: domain.RoleAnalyst}, 55)
	require.NoError(t, err)
	require.Equal(t, int64(55), got.ID)
}

func TestReportService_GetByID_ForbiddenOtherUser(t *testing.T) {
	ctx := context.Background()
	uRepo := &mocks.UserRepository{}
	txRepo := &mocks.TransactionRepository{}
	repRepo := &mocks.ReportRepository{}
	svc := service.NewReportService(uRepo, txRepo, repRepo, nil, "RUB")

	rep := &domain.Report{ID: 55, UserID: 2, Month: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	repRepo.On("GetByID", ctx, int64(55)).Return(rep, nil)

	_, err := svc.GetByID(ctx, &domain.User{ID: 1, Role: domain.RoleUser}, 55)
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindForbidden, app.Kind)
}
