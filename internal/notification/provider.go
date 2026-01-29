package notification

import (
	"context"
	"time"
)

type Provider interface {
	SendMonthlyReportReady(ctx context.Context, userID int64, month time.Time) error
}
