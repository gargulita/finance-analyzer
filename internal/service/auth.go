package service

import (
	"context"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	users repository.UserRepository
	jwtSecret []byte
	tokenTTL time.Duration
	bcryptCost int
}

type TokenPair struct {
	AccessToken string `json:"access_token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Claims struct {
	UserID int64 `json:"user_id"`
	Role domain.Role `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(users repository.UserRepository, jwtSecret string, ttl time.Duration, bcryptCost int) *AuthService {
	return &AuthService{users: users, jwtSecret: []byte(jwtSecret), tokenTTL: ttl, bcryptCost: bcryptCost}
}

func (s *AuthService) Register(ctx context.Context, email string, password string) (*domain.User, error) {
	if email == "" || password == "" {
		return nil, ierrs.New(ierrs.KindInvalid, "VALIDATION_ERROR", "email and password are required", nil)
	}
	if len(password) < 8 {
		return nil, ierrs.New(ierrs.KindInvalid, "WEAK_PASSWORD", "password must be at least 8 characters", nil)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "HASH_ERROR", "failed to hash password", nil)
	}

	u := &domain.User{Email: email, PasswordHash: string(hash), Role: domain.RoleUser}
	err = s.users.Create(ctx, u)
	if err != nil {
		return nil, ierrs.New(ierrs.KindConflict, "EMAIL_ALREADY_EXISTS", "user with this email already exists", nil)
	}
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindUnauth, "INVALID_CREDENTIALS", "invalid email or password", nil)
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read user", nil)
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return nil, ierrs.New(ierrs.KindUnauth, "INVALID_CREDENTIALS", "invalid email or password", nil)
	}

	exp := time.Now().UTC().Add(s.tokenTTL)
	claims := Claims{
		UserID: u.ID,
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user",
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.jwtSecret)
	if err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "TOKEN_SIGN_ERROR", "failed to sign token", nil)
	}
	return &TokenPair{AccessToken: signed, ExpiresAt: exp}, nil
}

func (s *AuthService) ParseToken(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (any, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, ierrs.New(ierrs.KindUnauth, "INVALID_TOKEN", "invalid token", nil)
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, ierrs.New(ierrs.KindUnauth, "INVALID_TOKEN", "invalid token", nil)
	}
	return claims, nil
}
