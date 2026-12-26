package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gargulita/finance-analyzer/internal/config"
	"github.com/gargulita/finance-analyzer/internal/domain"
	"github.com/gargulita/finance-analyzer/internal/logger"
	"github.com/gargulita/finance-analyzer/internal/notification"
	"github.com/gargulita/finance-analyzer/internal/repository"
	"github.com/gargulita/finance-analyzer/internal/service"
	httptransport "github.com/gargulita/finance-analyzer/internal/transport/http"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log, err := logger.New(cfg.Logging.Level, cfg.Logging.FilePath)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	db, err := repository.NewDB(cfg.DB.DSN)
	if err != nil {
		log.Fatal("db.connect_failed", zap.Error(err))
	}

	userRepo := repository.NewUserRepo(db)
	txRepo := repository.NewTransactionRepo(db)
	budgetRepo := repository.NewBudgetRepo(db)
	reportRepo := repository.NewReportRepo(db)

	if err := ensureAdminSeed(userRepo, cfg.Auth.AdminSeedEmail, cfg.Auth.AdminSeedPassword, cfg.Auth.BCryptCost); err != nil {
		log.Fatal("admin.seed_failed", zap.Error(err))
	}

	authSvc := service.NewAuthService(userRepo, cfg.Auth.JWTSecret, cfg.Auth.TokenTTL, cfg.Auth.BCryptCost)
	userSvc := service.NewUserService(userRepo)
	txSvc := service.NewTransactionService(txRepo, budgetRepo, userRepo)
	budgetSvc := service.NewBudgetService(budgetRepo, userRepo)
	notify := notification.NewLogProvider(log)
	reportSvc := service.NewReportService(userRepo, txRepo, reportRepo, notify, "RUB")

	srv := httptransport.New(
		cfg.HTTP.Addr,
		cfg.HTTP.ReadTimeout,
		cfg.HTTP.WriteTimeout,
		cfg.HTTP.IdleTimeout,
		cfg.HTTP.CORSOrigins,
		log,
		authSvc,
		userRepo,
		userSvc,
		txSvc,
		budgetSvc,
		reportSvc,
	)

	go func() {
		log.Info("http.start", zap.String("addr", cfg.HTTP.Addr))
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal("http.crash", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Info("http.shutdown")
	_ = srv.Shutdown(ctx)
}

func ensureAdminSeed(users repository.UserRepository, email, password string, bcryptCost int) error {
	if password == "" {
		return nil
	}
	ctx := context.Background()
	_, err := users.GetByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return err
	}
	u := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         domain.RoleAdmin,
	}
	return users.Create(ctx, u)
}
