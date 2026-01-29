package domain

import "time"

type Budget struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	UserID      int64     `gorm:"index;not null" json:"user_id"`
	Month       time.Time `gorm:"type:date;index;not null" json:"month"`
	Category    string    `gorm:"type:varchar(64);not null" json:"category"`
	LimitCents  int64     `gorm:"not null" json:"limit_cents"`
	Currency    string    `gorm:"type:varchar(3);not null" json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
