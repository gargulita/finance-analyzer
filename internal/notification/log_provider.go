package notification

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type LogProvider struct{ l *zap.Logger }

func NewLogProvider(l *zap.Logger) *LogProvider { return &LogProvider{l: l} }

func (p *LogProvider) SendMonthlyReportReady(ctx context.Context, userID int64, month time.Time) error {
	p.l.Info("notification.send", zap.Int64("user_id", userID), zap.String("month", month.Format("2006-01")))
	return nil
}
