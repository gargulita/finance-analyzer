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
	"gorm.io/gorm"
)

func TestBudgetService_Upsert_UserNotFound(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}

	svc := service.NewBudgetService(budgetRepo, userRepo)

	requester := &domain.User{ID: 1, Role: domain.RoleUser}

	budget := &domain.Budget{
		Month:      time.Now(),
		Category:   "food",
		LimitCents: 1000,
		Currency:   "RUB",
	}

	userRepo.
		On("GetByID", ctx, int64(1)).
		Return((*domain.User)(nil), gorm.ErrRecordNotFound)

	_, err := svc.Upsert(ctx, requester, budget)

	require.Error(t, err)
	appErr := err.(*ierrs.AppError)

	require.Equal(t, ierrs.KindNotFound, appErr.Kind)
	require.Equal(t, "USER_NOT_FOUND", appErr.Code)
}
