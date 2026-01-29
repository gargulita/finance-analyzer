package repository

import (
	"context"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
}

func WithTx(ctx context.Context, db *gorm.DB) (*gorm.DB, func(err error) error) {
	tx := db.WithContext(ctx).Begin()
	commitOrRollback := func(err error) error {
		if err != nil {
			_ = tx.Rollback().Error
			return err
		}
		return tx.Commit().Error
	}
	return tx, commitOrRollback
}
