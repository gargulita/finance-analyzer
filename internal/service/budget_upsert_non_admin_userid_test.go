package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBudgetService_Upsert_NonAdminForcesUserID(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}
	svc := service.NewBudgetService(budgetRepo, userRepo)

	requester := &domain.User{ID: 1, Role: domain.RoleUser}

	budget := &domain.Budget{
		UserID:     999, 
		Month:      time.Now(),
		Category:   "food",
		LimitCents: 1000,
		Currency:   "RUB",
	}

	userRepo.
		On("GetByID", ctx, int64(1)).
		Return(&domain.User{ID: 1}, nil)

	budgetRepo.
		On("Upsert", ctx, mock.MatchedBy(func(b *domain.Budget) bool {
			return b.UserID == 1 &&
				b.Category == "food" &&
				b.LimitCents == 1000 &&
				b.Currency == "RUB"
		})).
		Return(nil)

	res, err := svc.Upsert(ctx, requester, budget)
	require.NoError(t, err)
	require.Equal(t, int64(1), res.UserID)

	userRepo.AssertExpectations(t)
	budgetRepo.AssertExpectations(t)
}
