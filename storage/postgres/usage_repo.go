package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"audiototextbot/pkg/logger"
	"audiototextbot/storage"
)

type usageRepo struct {
	db  *pgxpool.Pool
	log logger.ILogger
}

func NewUsageRepo(db *pgxpool.Pool, log logger.ILogger) storage.IUsageStorage {
	return &usageRepo{db: db, log: log}
}

func (r *usageRepo) RecordUsage(ctx context.Context, usage *storage.APIUsage) error {
	usage.ID = uuid.NewString()
	query := `
		INSERT INTO api_usage (id, user_id, audio_duration_seconds, cost_usd, detected_language)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Exec(ctx, query,
		usage.ID,
		usage.UserID,
		usage.AudioDurationSeconds,
		usage.CostUSD,
		usage.DetectedLanguage,
	)
	return err
}

func (r *usageRepo) GetMonthlyUsage(ctx context.Context, userID string) (float64, error) {
	query := `
		SELECT COALESCE(SUM(cost_usd), 0) FROM api_usage
		WHERE user_id = $1 AND created_at >= date_trunc('month', CURRENT_DATE)
	`
	var total float64
	err := r.db.QueryRow(ctx, query, userID).Scan(&total)
	return total, err
}
