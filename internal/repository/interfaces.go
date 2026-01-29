package repository

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
)

type Pagination struct {
	Limit  int
	Offset int
}

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context, p Pagination) ([]domain.User, int64, error)
	UpdateRole(ctx context.Context, id int64, role domain.Role) error
}

type TransactionFilter struct {
	UserID   *int64
	From     *time.Time
	To       *time.Time
	Category *string
	Type     *domain.TransactionType
}

type TransactionRepository interface {
	Create(ctx context.Context, t *domain.Transaction) error
	GetByID(ctx context.Context, id int64) (*domain.Transaction, error)
	List(ctx context.Context, f TransactionFilter, p Pagination) ([]domain.Transaction, int64, error)
	SumExpenseByCategory(ctx context.Context, userID int64, month time.Time, currency string) (map[string]int64, int64, error)
	SumIncomeExpense(ctx context.Context, userID int64, month time.Time, currency string) (income int64, expense int64, err error)
	SumExpenseForCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (int64, error)
}

type BudgetRepository interface {
	Upsert(ctx context.Context, b *domain.Budget) error
	GetByID(ctx context.Context, id int64) (*domain.Budget, error)
	GetByUserMonthCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (*domain.Budget, error)
	List(ctx context.Context, userID int64, p Pagination) ([]domain.Budget, int64, error)
}

type ReportRepository interface {
	Upsert(ctx context.Context, r *domain.Report) error
	GetByID(ctx context.Context, id int64) (*domain.Report, error)
	List(ctx context.Context, userID int64, month *time.Time, p Pagination) ([]domain.Report, int64, error)
}
