package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"audiototextbot/pkg/logger"
	"audiototextbot/storage"
)

type userRepo struct {
	db  *pgxpool.Pool
	log logger.ILogger
}

func NewUserRepo(db *pgxpool.Pool, log logger.ILogger) storage.IUserStorage {
	return &userRepo{db: db, log: log}
}

func (r *userRepo) CreateOrUpdate(ctx context.Context, user *storage.User) error {
	query := `
		INSERT INTO users (telegram_id, username, first_name, last_name, language_code)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (telegram_id) DO UPDATE SET
			username = EXCLUDED.username,
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			updated_at = NOW()
		RETURNING id, language_code, role, is_blocked, is_premium, stars, streak, max_streak, last_active_date, total_conversions, remaining_seconds, last_bonus_date, coin_balance, premium_until
	`
	return r.db.QueryRow(ctx, query,
		user.TelegramID,
		user.Username,
		user.FirstName,
		user.LastName,
		user.LanguageCode,
	).Scan(&user.ID, &user.LanguageCode, &user.Role, &user.IsBlocked, &user.IsPremium, &user.Stars, &user.Streak, &user.MaxStreak, &user.LastActiveDate, &user.TotalConversions, &user.RemainingSeconds, &user.LastBonusDate, &user.CoinBalance, &user.PremiumUntil)
}

func (r *userRepo) GetByTelegramID(ctx context.Context, telegramID int64) (*storage.User, error) {
	query := `
		SELECT id, telegram_id, username, first_name, last_name, language_code, role, is_blocked, is_premium, stars, streak, max_streak, last_active_date, total_conversions, remaining_seconds, last_bonus_date, coin_balance, premium_until
		FROM users WHERE telegram_id = $1
	`
	user := &storage.User{}
	err := r.db.QueryRow(ctx, query, telegramID).Scan(
		&user.ID,
		&user.TelegramID,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.LanguageCode,
		&user.Role,
		&user.IsBlocked,
		&user.IsPremium,
		&user.Stars,
		&user.Streak,
		&user.MaxStreak,
		&user.LastActiveDate,
		&user.TotalConversions,
		&user.RemainingSeconds,
		&user.LastBonusDate,
		&user.CoinBalance,
		&user.PremiumUntil,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) SetRole(ctx context.Context, telegramID int64, role string) error {
	query := `UPDATE users SET role = $1, updated_at = NOW() WHERE telegram_id = $2`
	_, err := r.db.Exec(ctx, query, role, telegramID)
	return err
}

func (r *userRepo) SetBlocked(ctx context.Context, telegramID int64, blocked bool) error {
	query := `UPDATE users SET is_blocked = $1, updated_at = NOW() WHERE telegram_id = $2`
	_, err := r.db.Exec(ctx, query, blocked, telegramID)
	return err
}

func (r *userRepo) SetLanguage(ctx context.Context, telegramID int64, lang string) error {
	query := `UPDATE users SET language_code = $1, updated_at = NOW() WHERE telegram_id = $2`
	_, err := r.db.Exec(ctx, query, lang, telegramID)
	return err
}

func (r *userRepo) AddStars(ctx context.Context, telegramID int64, stars int) error {
	query := `UPDATE users SET stars = stars + $1, updated_at = NOW() WHERE telegram_id = $2`
	_, err := r.db.Exec(ctx, query, stars, telegramID)
	return err
}

func (r *userRepo) UseStars(ctx context.Context, telegramID int64, stars int) error {
	query := `UPDATE users SET stars = stars - $1, updated_at = NOW() WHERE telegram_id = $2 AND stars >= $1`
	_, err := r.db.Exec(ctx, query, stars, telegramID)
	return err
}

func (r *userRepo) UpdateStreak(ctx context.Context, telegramID int64) error {
	today := time.Now().Format("2006-01-02")
	query := `
		UPDATE users SET
			streak = CASE
				WHEN last_active_date = CURRENT_DATE - INTERVAL '1 day' THEN streak + 1
				WHEN last_active_date = CURRENT_DATE THEN streak
				ELSE 1
			END,
			max_streak = CASE
				WHEN last_active_date = CURRENT_DATE - INTERVAL '1 day' AND streak + 1 > max_streak THEN streak + 1
				WHEN streak > max_streak THEN streak
				ELSE max_streak
			END,
			last_active_date = $1,
			total_conversions = total_conversions + 1,
			updated_at = NOW()
		WHERE telegram_id = $2
	`
	_, err := r.db.Exec(ctx, query, today, telegramID)
	return err
}

func (r *userRepo) GetAllUsers(ctx context.Context) ([]*storage.User, error) {
	query := `
		SELECT id, telegram_id, username, first_name, last_name, language_code, role, is_blocked, is_premium, stars, streak, max_streak, last_active_date, total_conversions, remaining_seconds, coin_balance
		FROM users ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*storage.User
	for rows.Next() {
		user := &storage.User{}
		if err := rows.Scan(
			&user.ID,
			&user.TelegramID,
			&user.Username,
			&user.FirstName,
			&user.LastName,
			&user.LanguageCode,
			&user.Role,
			&user.IsBlocked,
			&user.IsPremium,
			&user.Stars,
			&user.Streak,
			&user.MaxStreak,
			&user.LastActiveDate,
			&user.TotalConversions,
			&user.RemainingSeconds,
			&user.CoinBalance,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *userRepo) AddUsage(ctx context.Context, telegramID int64, costUSD float64) error {
	query := `
		UPDATE users SET 
			monthly_usage_usd = monthly_usage_usd + $1,
			updated_at = NOW()
		WHERE telegram_id = $2
	`
	_, err := r.db.Exec(ctx, query, costUSD, telegramID)
	return err
}

func (r *userRepo) CheckUsageLimit(ctx context.Context, telegramID int64) (bool, float64, error) {
	query := `
		SELECT COALESCE(monthly_usage_usd, 0), COALESCE(usage_limit_usd, 1), is_premium, role, remaining_seconds, premium_until
		FROM users WHERE telegram_id = $1
	`
	var monthlyUsage, usageLimit float64
	var isPremium bool
	var role string
	var remainingSeconds int
	var premiumUntil *time.Time
	
	err := r.db.QueryRow(ctx, query, telegramID).Scan(&monthlyUsage, &usageLimit, &isPremium, &role, &remainingSeconds, &premiumUntil)
	if err != nil {
		return false, 0, err
	}
	
	if role == "admin" {
		return true, 999999, nil
	}
	
	if premiumUntil != nil && premiumUntil.After(time.Now()) {
		return true, 999999, nil
	}
	
	if remainingSeconds > 0 {
		return true, float64(remainingSeconds), nil
	}
	
	return false, 0, nil
}

func (r *userRepo) UseTime(ctx context.Context, telegramID int64, seconds int) error {
	query := `
		UPDATE users SET 
			remaining_seconds = GREATEST(remaining_seconds - $1, 0),
			updated_at = NOW()
		WHERE telegram_id = $2
	`
	_, err := r.db.Exec(ctx, query, seconds, telegramID)
	return err
}

func (r *userRepo) AddDailyBonus(ctx context.Context, telegramID int64) (bool, error) {
	query := `
		UPDATE users SET 
			remaining_seconds = remaining_seconds + 120,
			last_bonus_date = CURRENT_DATE,
			updated_at = NOW()
		WHERE telegram_id = $1 AND (last_bonus_date IS NULL OR last_bonus_date < CURRENT_DATE)
		RETURNING remaining_seconds
	`
	var remaining int
	err := r.db.QueryRow(ctx, query, telegramID).Scan(&remaining)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *userRepo) AddCoins(ctx context.Context, telegramID int64, coins int) error {
	query := `UPDATE users SET coin_balance = coin_balance + $1, updated_at = NOW() WHERE telegram_id = $2`
	_, err := r.db.Exec(ctx, query, coins, telegramID)
	return err
}

func (r *userRepo) UseCoins(ctx context.Context, telegramID int64, coins int) error {
	query := `UPDATE users SET coin_balance = coin_balance - $1, updated_at = NOW() WHERE telegram_id = $2 AND coin_balance >= $1`
	_, err := r.db.Exec(ctx, query, coins, telegramID)
	return err
}

func (r *userRepo) AddPremiumTime(ctx context.Context, telegramID int64, minutes int) error {
	query := `
		UPDATE users SET 
			remaining_seconds = remaining_seconds + ($1 * 60),
			updated_at = NOW()
		WHERE telegram_id = $2
	`
	_, err := r.db.Exec(ctx, query, minutes, telegramID)
	return err
}
