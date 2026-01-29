package domain

import (
	"time"

	"gorm.io/datatypes"
)

type Report struct {
	ID                int64          `gorm:"primaryKey" json:"id"`
	UserID            int64          `gorm:"index;not null" json:"user_id"`
	Month             time.Time      `gorm:"type:date;index;not null" json:"month"`
	TotalIncomeCents  int64          `gorm:"not null" json:"total_income_cents"`
	TotalExpenseCents int64          `gorm:"not null" json:"total_expense_cents"`
	ExpensesByCategory datatypes.JSON `gorm:"type:jsonb;not null" json:"expenses_by_category"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}
