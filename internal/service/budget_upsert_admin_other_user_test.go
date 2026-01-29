package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBudgetService_Upsert_AdminCanUpsertForOtherUser(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}
	svc := service.NewBudgetService(budgetRepo, userRepo)

	admin := &domain.User{ID: 777, Role: domain.RoleAdmin}

	budget := &domain.Budget{
		UserID:     2,
		Month:      time.Now(),
		Category:   "food",
		LimitCents: 1000,
		Currency:   "RUB",
	}

	userRepo.
		On("GetByID", ctx, int64(2)).
		Return(&domain.User{ID: 2}, nil)

	budgetRepo.
		On("Upsert", ctx, budget).
		Return(nil)

	res, err := svc.Upsert(ctx, admin, budget)
	require.NoError(t, err)
	require.Equal(t, int64(2), res.UserID)

	userRepo.AssertExpectations(t)
	budgetRepo.AssertExpectations(t)
}
