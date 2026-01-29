package repository

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BudgetRepoGorm struct{ db *gorm.DB }

func NewBudgetRepo(db *gorm.DB) *BudgetRepoGorm { return &BudgetRepoGorm{db: db} }

func (r *BudgetRepoGorm) Upsert(ctx context.Context, b *domain.Budget) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "month"}, {Name: "category"}, {Name: "currency"}},
		DoUpdates: clause.AssignmentColumns([]string{"limit_cents", "updated_at"}),
	}).Create(b).Error
}

func (r *BudgetRepoGorm) GetByID(ctx context.Context, id int64) (*domain.Budget, error) {
	var b domain.Budget
	err := r.db.WithContext(ctx).First(&b, id).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BudgetRepoGorm) GetByUserMonthCategory(ctx context.Context, userID int64, month time.Time, category string, currency string) (*domain.Budget, error) {
	var b domain.Budget
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND month = ? AND category = ? AND currency = ?", userID, month, category, currency).
		First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BudgetRepoGorm) List(ctx context.Context, userID int64, p Pagination) ([]domain.Budget, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Budget{}).Where("user_id = ?", userID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []domain.Budget
	if err := q.Order("month DESC, id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

var _ BudgetRepository = (*BudgetRepoGorm)(nil)
