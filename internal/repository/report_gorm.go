package repository

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReportRepoGorm struct{ db *gorm.DB }

func NewReportRepo(db *gorm.DB) *ReportRepoGorm { return &ReportRepoGorm{db: db} }

func (r *ReportRepoGorm) Upsert(ctx context.Context, rep *domain.Report) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "month"}},
		DoUpdates: clause.AssignmentColumns([]string{"total_income_cents", "total_expense_cents", "expenses_by_category", "updated_at"}),
	}).Create(rep).Error
}

func (r *ReportRepoGorm) GetByID(ctx context.Context, id int64) (*domain.Report, error) {
	var rep domain.Report
	err := r.db.WithContext(ctx).First(&rep, id).Error
	if err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *ReportRepoGorm) List(ctx context.Context, userID int64, month *time.Time, p Pagination) ([]domain.Report, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Report{})
	if userID != 0 {
		q = q.Where("user_id = ?", userID)
	}
	if month != nil {
		q = q.Where("month = ?", *month)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []domain.Report
	if err := q.Order("month DESC, id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

var _ ReportRepository = (*ReportRepoGorm)(nil)
