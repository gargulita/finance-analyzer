package service_test

import (
	"context"
	"testing"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBudgetService_GetByID_Forbidden(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}

	svc := service.NewBudgetService(budgetRepo, userRepo)

	requester := &domain.User{ID: 1, Role: domain.RoleUser}

	budgetRepo.
		On("GetByID", ctx, int64(1)).
		Return(&domain.Budget{ID: 1, UserID: 999}, nil)

	_, err := svc.GetByID(ctx, requester, 1)

	require.Error(t, err)
	appErr := err.(*ierrs.AppError)

	require.Equal(t, ierrs.KindForbidden, appErr.Kind)
	require.Equal(t, "FORBIDDEN", appErr.Code)
}
