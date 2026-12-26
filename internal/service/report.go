package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gargulita/finance-analyzer/internal/domain"
	ierrs "github.com/gargulita/finance-analyzer/internal/errors"
	"github.com/gargulita/finance-analyzer/internal/notification"
	"github.com/gargulita/finance-analyzer/internal/repository"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ReportService struct {
	users           repository.UserRepository
	txs             repository.TransactionRepository
	reports         repository.ReportRepository
	notify          notification.Provider
	defaultCurrency string
}

func NewReportService(users repository.UserRepository, txs repository.TransactionRepository, reports repository.ReportRepository, notify notification.Provider, defaultCurrency string) *ReportService {
	if defaultCurrency == "" {
		defaultCurrency = "RUB"
	}
	return &ReportService{users: users, txs: txs, reports: reports, notify: notify, defaultCurrency: defaultCurrency}
}

func (s *ReportService) GenerateMonthlyForUser(ctx context.Context, userID int64, month time.Time) (*domain.Report, error) {
	month = MonthStart(month)
	expByCat, _, err := s.txs.SumExpenseByCategory(ctx, userID, month, s.defaultCurrency)
	if err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to aggregate expenses", nil)
	}
	income, expense, err := s.txs.SumIncomeExpense(ctx, userID, month, s.defaultCurrency)
	if err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to aggregate income/expense", nil)
	}
	b, _ := json.Marshal(expByCat)
	rep := &domain.Report{
		UserID:             userID,
		Month:              month,
		TotalIncomeCents:   income,
		TotalExpenseCents:  expense,
		ExpensesByCategory: datatypes.JSON(b),
	}
	if err := s.reports.Upsert(ctx, rep); err != nil {
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to upsert report", nil)
	}
	if s.notify != nil {
		_ = s.notify.SendMonthlyReportReady(ctx, userID, month)
	}
	return rep, nil
}

func (s *ReportService) GenerateMonthlyForAllUsers(ctx context.Context, month time.Time) error {
	limit := 100
	offset := 0
	for {
		users, total, err := s.users.List(ctx, repository.Pagination{Limit: limit, Offset: offset})
		if err != nil {
			return ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to list users", nil)
		}
		for _, u := range users {
			if _, err := s.GenerateMonthlyForUser(ctx, u.ID, month); err != nil {
				return err
			}
		}
		offset += len(users)
		if int64(offset) >= total || len(users) == 0 {
			break
		}
	}
	return nil
}

func (s *ReportService) GetByID(ctx context.Context, requester *domain.User, id int64) (*domain.Report, error) {
	rep, err := s.reports.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ierrs.New(ierrs.KindNotFound, "REPORT_NOT_FOUND", "report not found", nil)
		}
		return nil, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to read report", nil)
	}
	if requester.Role != domain.RoleAdmin && requester.Role != domain.RoleAnalyst && rep.UserID != requester.ID {
		return nil, ierrs.New(ierrs.KindForbidden, "FORBIDDEN", "not enough permissions", nil)
	}
	return rep, nil
}

func (s *ReportService) List(ctx context.Context, requester *domain.User, targetUserID int64, month *time.Time, limit, offset int) ([]domain.Report, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	if month != nil {
		m := MonthStart(*month)
		month = &m
	}
	userID := requester.ID
	if requester.Role == domain.RoleAdmin || requester.Role == domain.RoleAnalyst {
		userID = targetUserID
	}
	items, total, err := s.reports.List(ctx, userID, month, repository.Pagination{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, ierrs.New(ierrs.KindInternal, "DB_ERROR", "failed to list reports", nil)
	}
	return items, total, nil
}
