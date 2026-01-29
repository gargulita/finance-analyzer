package service_test

import (
	"context"
	"testing"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserService_UpdateRole_ForbiddenForNonAdmin(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewUserService(userRepo)

	err := svc.UpdateRole(ctx, &domain.User{ID: 1, Role: domain.RoleUser}, 2, domain.RoleAdmin)
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindForbidden, app.Kind)
	require.Equal(t, "FORBIDDEN", app.Code)
}

func TestUserService_UpdateRole_AdminSuccess(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewUserService(userRepo)

	userRepo.On("UpdateRole", ctx, int64(2), domain.RoleAnalyst).Return(nil)
	err := svc.UpdateRole(ctx, &domain.User{ID: 1, Role: domain.RoleAdmin}, 2, domain.RoleAnalyst)
	require.NoError(t, err)
	userRepo.AssertExpectations(t)
}

func TestUserService_GetByID_ForbiddenOtherUser(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewUserService(userRepo)

	_, err := svc.GetByID(ctx, &domain.User{ID: 1, Role: domain.RoleUser}, 2)
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindForbidden, app.Kind)
}

func TestUserService_List_AdminPaginationDefaults(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewUserService(userRepo)

	userRepo.On("List", ctx, repository.Pagination{Limit: 20, Offset: 0}).Return([]domain.User{}, int64(0), nil)
	_, _, err := svc.List(ctx, &domain.User{ID: 1, Role: domain.RoleAdmin}, 0, -5)
	require.NoError(t, err)
	userRepo.AssertExpectations(t)
}

func TestUserService_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewUserService(userRepo)

	userRepo.On("GetByID", ctx, int64(1)).Return((*domain.User)(nil), gorm.ErrRecordNotFound)
	_, err := svc.GetByID(ctx, &domain.User{ID: 1, Role: domain.RoleAdmin}, 1)
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindNotFound, app.Kind)
}
