package service

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"gorm.io/gorm"
)

type TransactionService struct {
	txs     repository.TransactionRepository
	budgets repository.BudgetRepository
	users   repository.UserRepository
}

func NewTransactionService(txs repository.TransactionRepository, budgets repository.BudgetRepository, users repository.UserRepository) *TransactionService {
	return &TransactionService{txs: txs, budgets: budgets, users: users}
}

var allowedCurrencies = map[string]struct{}{"RUB": {}, "USD": {}, "EUR": {}}

func (s *TransactionService) Create(ctx context.Context, requester *domain.User, t *domain.Transaction) (*domain.Transaction, error) {
	if requester.Role != domain.RoleAdmin {
		t.UserID = requester.ID
	}
	if t.UserID == 0 {
		t.UserID = requester.ID
	}
	if requester.Role != domain.RoleAdmin && t.UserID != requester.ID {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}

	if _, err := s.users.GetByID(ctx, t.UserID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "USER_NOT_FOUND", "user not found", map[string]any{"user_id": t.UserID})
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read user", nil)
	}

	if !t.Type.IsValid() {
		return nil, ierrs.New(ierrs.KindInvalid, "INVALID_TYPE", "transaction type is invalid", nil)
	}
	if t.Category == "" {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "category is required", nil)
	}
	if t.AmountCents <= 0 {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "amount_cents must be > 0", nil)
	}
	if _, ok := allowedCurrencies[t.Currency]; !ok {
		return nil, ierrs.New(ierrs.KindInvalid, "INVALID_CURRENCY", "unsupported currency", map[string]any{"currency": t.Currency})
	}
	if t.OccurredAt.IsZero() {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "occurred_at is required", nil)
	}
	if t.OccurredAt.After(time.Now().UTC().Add(5 * time.Second)) {
		return nil, ierrs.New(ierrs.KindInvalid, "DATE_IN_FUTURE", "occurred_at cannot be in the future", nil)
	}

	if t.Type == domain.TransactionExpense {
		month := MonthStart(t.OccurredAt)
		b, err := s.budgets.GetByUserMonthCategory(ctx, t.UserID, month, t.Category, t.Currency)
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read budget", nil)
		}
		if err == nil {
			spent, err := s.txs.SumExpenseForCategory(ctx, t.UserID, month, t.Category, t.Currency)
			if err != nil {
				return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to sum expenses", nil)
			}
			if spent+t.AmountCents > b.LimitCents {
				return nil, ierrs.New(ierrs.KindConflict, "BUDGET_EXCEEDED", "budget limit exceeded", map[string]any{
					"month":         month.Format("2006-01"),
					"category":      t.Category,
					"limit_cents":   b.LimitCents,
					"spent_cents":   spent,
					"attempt_cents": t.AmountCents,
				})
			}
		}
	}

	if err := s.txs.Create(ctx, t); err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to create transaction", nil)
	}
	return t, nil
}

func (s *TransactionService) GetByID(ctx context.Context, requester *domain.User, id int64) (*domain.Transaction, error) {
	t, err := s.txs.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "TRANSACTION_NOT_FOUND", "transaction not found", nil)
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read transaction", nil)
	}
	if requester.Role != domain.RoleAdmin && t.UserID != requester.ID {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	return t, nil
}

func (s *TransactionService) List(ctx context.Context, requester *domain.User, f repository.TransactionFilter, limit, offset int) ([]domain.Transaction, int64, error) {
	if requester.Role != domain.RoleAdmin {
		f.UserID = &requester.ID
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := s.txs.List(ctx, f, repository.Pagination{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to list transactions", nil)
	}
	return items, total, nil
}
