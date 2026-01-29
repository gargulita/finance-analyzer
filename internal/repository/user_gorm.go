package repository

import (
	"context"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	"gorm.io/gorm"
)

type UserRepoGorm struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepoGorm { return &UserRepoGorm{db: db} }

func (r *UserRepoGorm) Create(ctx context.Context, u *domain.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepoGorm) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	var u domain.User
	err := r.db.WithContext(ctx).First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepoGorm) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepoGorm) List(ctx context.Context, p Pagination) ([]domain.User, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.User{})
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []domain.User
	if err := q.Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *UserRepoGorm) UpdateRole(ctx context.Context, id int64, role domain.Role) error {
    res := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Update("role", role)
    if res.Error != nil {
        return res.Error
    }
    if res.RowsAffected == 0 {
        return gorm.ErrRecordNotFound
    }
    return nil
}
