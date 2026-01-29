package service_test

import (
	"context"
	"testing"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBudgetService_List_DbError(t *testing.T) {
	ctx := context.Background()

	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}

	svc := service.NewBudgetService(budgetRepo, userRepo)

	requester := &domain.User{ID: 1, Role: domain.RoleUser}

	budgetRepo.
		On("List", ctx, int64(1), repository.Pagination{
			Limit:  20,
			Offset: 0,
		}).
		Return([]domain.Budget(nil), int64(0), gorm.ErrInvalidDB)

	_, _, err := svc.List(ctx, requester, 0, -1)

	require.Error(t, err)
	appErr := err.(*ierrs.AppError)

	require.Equal(t, ierrs.KindInternal, appErr.Kind)
	require.Equal(t, "DB_ERROR", appErr.Code)
}
