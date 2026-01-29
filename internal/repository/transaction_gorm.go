package repository

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"gorm.io/gorm"
)

type TransactionRepoGorm struct{ db *gorm.DB }

func NewTransactionRepo(db *gorm.DB) *TransactionRepoGorm { return &TransactionRepoGorm{db: db} }

func (r *TransactionRepoGorm) Create(ctx context.Context, t *domain.Transaction) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TransactionRepoGorm) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	var t domain.Transaction
	err := r.db.WithContext(ctx).First(&t, id).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TransactionRepoGorm) List(ctx context.Context, f TransactionFilter, p Pagination) ([]domain.Transaction, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Transaction{})
	if f.UserID != nil {
		q = q.Where("user_id = ?", *f.UserID)
	}
	if f.From != nil {
		q = q.Where("occurred_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("occurred_at < ?", *f.To)
	}
	if f.Category != nil {
		q = q.Where("category = ?", *f.Category)
	}
	if f.Type != nil {
		q = q.Where("type = ?", *f.Type)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []domain.Transaction
	if err := q.Order("occurred_at DESC, id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *TransactionRepoGorm) SumExpenseForCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (int64, error) {
	start := month
	end := month.AddDate(0, 1, 0)
	var sum int64
	row := r.db.WithContext(ctx).
		Model(&domain.Transaction{}).
		Select("COALESCE(SUM(amount_cents),0)").
		Where("user_id = ? AND type = ? AND currency = ? AND category = ? AND occurred_at >= ? AND occurred_at < ?",
			userID, domain.TransactionExpense, currency, category, start, end)
	if err := row.Scan(&sum).Error; err != nil {
		return 0, err
	}
	return sum, nil
}

func (r *TransactionRepoGorm) SumExpenseByCategory(ctx context.Context, userID int64, month time.Time, currency string) (map[string]int64, int64, error) {
	start := month
	end := month.AddDate(0, 1, 0)

	type rec struct {
		Category string
		Sum      int64
	}
	var rows []rec
	if err := r.db.WithContext(ctx).
		Model(&domain.Transaction{}).
		Select("category, COALESCE(SUM(amount_cents),0) AS sum").
		Where("user_id = ? AND type = ? AND currency = ? AND occurred_at >= ? AND occurred_at < ?",
			userID, domain.TransactionExpense, currency, start, end).
		Group("category").
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	m := make(map[string]int64, len(rows))
	var total int64
	for _, r := range rows {
		m[r.Category] = r.Sum
		total += r.Sum
	}
	return m, total, nil
}

func (r *TransactionRepoGorm) SumIncomeExpense(ctx context.Context, userID int64, month time.Time, currency string) (income int64, expense int64, err error) {
	start := month
	end := month.AddDate(0, 1, 0)

	type rec struct {
		Type domain.TransactionType
		Sum  int64
	}
	var rows []rec
	err = r.db.WithContext(ctx).
		Model(&domain.Transaction{}).
		Select("type, COALESCE(SUM(amount_cents),0) AS sum").
		Where("user_id = ? AND currency = ? AND occurred_at >= ? AND occurred_at < ?", userID, currency, start, end).
		Group("type").
		Scan(&rows).Error
	if err != nil {
		return 0, 0, err
	}
	for _, row := range rows {
		switch row.Type {
		case domain.TransactionIncome:
			income = row.Sum
		case domain.TransactionExpense:
			expense = row.Sum
		}
	}
	return income, expense, nil
}

var _ TransactionRepository = (*TransactionRepoGorm)(nil)
