package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gargulita/finance-analyzer/internal/domain"
	ierrs "github.com/gargulita/finance-analyzer/internal/errors"
	"github.com/gargulita/finance-analyzer/internal/mocks"
	"github.com/gargulita/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBudgetService_Upsert_ValidationError(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}
	svc := service.NewBudgetService(budgetRepo, userRepo)

	requester := &domain.User{ID: 1, Role: domain.RoleUser}

	userRepo.
		On("GetByID", ctx, int64(1)).
		Return(&domain.User{ID: 1}, nil)

	budget := &domain.Budget{
		Month:      time.Now(),
		Category:   "food",
		LimitCents: 0,
		Currency:   "RUB",
	}

	_, err := svc.Upsert(ctx, requester, budget)
	require.Error(t, err)

	appErr := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindInvalid, appErr.Kind)
	require.Equal(t, "VALIDATION_ERROR", appErr.Code)

	userRepo.AssertExpectations(t)
}
