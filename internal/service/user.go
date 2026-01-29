package service

import (
	"context"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"gorm.io/gorm"
)

type UserService struct{
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) *UserService { return &UserService{users: users} }

func (s *UserService) GetByID(ctx context.Context, requester *domain.User, id int64) (*domain.User, error) {
	if requester.Role != domain.RoleAdmin && requester.ID != id {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "USER_NOT_FOUND", "user not found", nil)
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read user", nil)
	}
	return u, nil
}

func (s *UserService) List(ctx context.Context, requester *domain.User, limit, offset int) ([]domain.User, int64, error) {
	if requester.Role != domain.RoleAdmin {
		return nil, 0, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.users.List(ctx, repository.Pagination{Limit: limit, Offset: offset})
}

func (s *UserService) UpdateRole(ctx context.Context, requester *domain.User, id int64, role domain.Role) error {
	if requester.Role != domain.RoleAdmin {
		return ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	if !role.IsValid() {
		return ierrs.New(ierrs.KindInvalid, "INVALID_ROLE", "role is invalid", map[string]any{"role": role})
	}
	if err := s.users.UpdateRole(ctx, id, role); err != nil {
		if err == gorm.ErrRecordNotFound {
			return ierrs.New(ierrs.KindNotFound, "USER_NOT_FOUND", "user not found", nil)
		}
		return ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to update role", nil)
	}
	return nil
}
