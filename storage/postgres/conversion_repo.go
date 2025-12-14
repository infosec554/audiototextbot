package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"audiototextbot/pkg/logger"
	"audiototextbot/storage"
)

type conversionRepo struct {
	db  *pgxpool.Pool
	log logger.ILogger
}

func NewConversionRepo(db *pgxpool.Pool, log logger.ILogger) storage.IConversionStorage {
	return &conversionRepo{db: db, log: log}
}

func (r *conversionRepo) Create(ctx context.Context, conv *storage.Conversion) error {
	conv.ID = uuid.NewString()
	query := `
		INSERT INTO conversions (id, user_id, type, input_file_id, output_file_id, input_text, output_text, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		conv.ID,
		conv.UserID,
		conv.Type,
		conv.InputFileID,
		conv.OutputFileID,
		conv.InputText,
		conv.OutputText,
		conv.Status,
	)
	return err
}

func (r *conversionRepo) UpdateStatus(ctx context.Context, id string, status string, errorMsg string) error {
	query := `UPDATE conversions SET status = $1, error_message = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, status, errorMsg, id)
	return err
}

func (r *conversionRepo) GetByUserID(ctx context.Context, userID string) ([]*storage.Conversion, error) {
	query := `
		SELECT id, user_id, type, input_file_id, output_file_id, input_text, output_text, status, error_message
		FROM conversions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversions []*storage.Conversion
	for rows.Next() {
		conv := &storage.Conversion{}
		if err := rows.Scan(
			&conv.ID,
			&conv.UserID,
			&conv.Type,
			&conv.InputFileID,
			&conv.OutputFileID,
			&conv.InputText,
			&conv.OutputText,
			&conv.Status,
			&conv.ErrorMessage,
		); err != nil {
			return nil, err
		}
		conversions = append(conversions, conv)
	}
	return conversions, nil
}

func (r *conversionRepo) CountTodayByUserID(ctx context.Context, userID string) (int, error) {
	query := `
		SELECT COUNT(*) FROM conversions
		WHERE user_id = $1 AND created_at >= CURRENT_DATE AND status = 'completed'
	`
	var count int
	err := r.db.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}
