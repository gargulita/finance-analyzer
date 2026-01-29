package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTransactionCreate_BudgetExceeded(t *testing.T) {
	ctx := context.Background()
	txRepo := &mocks.TransactionRepository{}
	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}

	svc := service.NewTransactionService(txRepo, budgetRepo, userRepo)

	user := &domain.User{ID: 10, Role: domain.RoleUser}
	occurred := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	month := service.MonthStart(occurred)
	b := &domain.Budget{ID: 1, UserID: 10, Month: month, Category: "food", Currency: "RUB", LimitCents: 1000}

	userRepo.On("GetByID", ctx, int64(10)).Return(user, nil)

	budgetRepo.On("GetByUserMonthCategory", ctx, int64(10), month, "food", "RUB").Return(b, nil)
	txRepo.On("SumExpenseForCategory", ctx, int64(10), month, "food", "RUB").Return(int64(900), nil)

	tr := &domain.Transaction{UserID: 10, Type: domain.TransactionExpense, Category: "food", AmountCents: 200, Currency: "RUB", OccurredAt: occurred}

	_, err := svc.Create(ctx, user, tr)
	require.Error(t, err)
	app, ok := err.(*ierrs.AppError)
	require.True(t, ok)
	require.Equal(t, ierrs.KindConflict, app.Kind)
	require.Equal(t, "BUDGET_EXCEEDED", app.Code)

	txRepo.AssertExpectations(t)
	budgetRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
}

func TestTransactionCreate_NoBudget_AllowsCreate(t *testing.T) {
	ctx := context.Background()
	txRepo := &mocks.TransactionRepository{}
	budgetRepo := &mocks.BudgetRepository{}
	userRepo := &mocks.UserRepository{}

	svc := service.NewTransactionService(txRepo, budgetRepo, userRepo)

	user := &domain.User{ID: 10, Role: domain.RoleUser}
	occurred := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	month := service.MonthStart(occurred)

	userRepo.On("GetByID", ctx, int64(10)).Return(user, nil)

	budgetRepo.On("GetByUserMonthCategory", ctx, int64(10), month, "food", "RUB").Return((*domain.Budget)(nil), gorm.ErrRecordNotFound)
	txRepo.On("Create", ctx, mock.Anything).Return(nil)

	tr := &domain.Transaction{UserID: 999, Type: domain.TransactionExpense, Category: "food", AmountCents: 200, Currency: "RUB", OccurredAt: occurred}
	created, err := svc.Create(ctx, user, tr)
	require.NoError(t, err)
	require.Equal(t, int64(10), created.UserID)

	txRepo.AssertExpectations(t)
	budgetRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
}
