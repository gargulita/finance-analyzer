package service_test

import (
	"context"
	"testing"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/mocks"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestAuthService_Register_WeakPassword(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewAuthService(userRepo, "secret", 0, bcrypt.MinCost)

	_, err := svc.Register(ctx, "test@example.com", "123")
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, "WEAK_PASSWORD", app.Code)
}

func TestAuthService_Login_InvalidCredentials_NotFound(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewAuthService(userRepo, "secret", 0, bcrypt.MinCost)

	userRepo.On("GetByEmail", ctx, "nope@example.com").Return((*domain.User)(nil), gorm.ErrRecordNotFound)

	_, err := svc.Login(ctx, "nope@example.com", "password")
	require.Error(t, err)
	app := err.(*ierrs.AppError)
	require.Equal(t, ierrs.KindUnauth, app.Kind)
	require.Equal(t, "INVALID_CREDENTIALS", app.Code)
}

func TestAuthService_Login_Success(t *testing.T) {
	ctx := context.Background()
	userRepo := &mocks.UserRepository{}
	svc := service.NewAuthService(userRepo, "secret", 0, bcrypt.MinCost)

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	userRepo.On("GetByEmail", ctx, "user@example.com").Return(&domain.User{ID: 7, Email: "user@example.com", PasswordHash: string(hash), Role: domain.RoleUser}, nil)

	tok, err := svc.Login(ctx, "user@example.com", "password123")
	require.NoError(t, err)
	require.NotEmpty(t, tok.AccessToken)
}
