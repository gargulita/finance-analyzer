package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gargulitaaa/finance-analyzer/internal/config"
	"github.com/gargulitaaa/finance-analyzer/internal/logger"
	"github.com/gargulitaaa/finance-analyzer/internal/notification"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"go.uber.org/zap"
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
	reportRepo := repository.NewReportRepo(db)
	notify := notification.NewLogProvider(log)
	reportSvc := service.NewReportService(userRepo, txRepo, reportRepo, notify, "RUB")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(cfg.Worker.Interval)
	defer ticker.Stop()

	log.Info("worker.start", zap.Duration("interval", cfg.Worker.Interval))

	run := func() {
		month := service.MonthStart(time.Now().UTC())
		log.Info("worker.tick", zap.String("month", month.Format("2006-01")))
		if err := reportSvc.GenerateMonthlyForAllUsers(ctx, month); err != nil {
			log.Error("worker.run_failed", zap.Error(err))
		}
	}

	run()

	for {
		select {
		case <-ticker.C:
			run()
		case <-stop:
			log.Info("worker.shutdown")
			return
		case <-ctx.Done():
			return
		}
	}
}
