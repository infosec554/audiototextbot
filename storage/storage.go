package storage

import (
	"context"
	"time"
)

type IStorage interface {
	User() IUserStorage
	Conversion() IConversionStorage
	Usage() IUsageStorage
	Close()
}

type IUserStorage interface {
	CreateOrUpdate(ctx context.Context, user *User) error
	GetByTelegramID(ctx context.Context, telegramID int64) (*User, error)
	SetRole(ctx context.Context, telegramID int64, role string) error
	SetBlocked(ctx context.Context, telegramID int64, blocked bool) error
	SetLanguage(ctx context.Context, telegramID int64, lang string) error
	AddStars(ctx context.Context, telegramID int64, stars int) error
	UseStars(ctx context.Context, telegramID int64, stars int) error
	UpdateStreak(ctx context.Context, telegramID int64) error
	AddUsage(ctx context.Context, telegramID int64, costUSD float64) error
	CheckUsageLimit(ctx context.Context, telegramID int64) (bool, float64, error)
	UseTime(ctx context.Context, telegramID int64, seconds int) error
	AddDailyBonus(ctx context.Context, telegramID int64) (bool, error)
	AddCoins(ctx context.Context, telegramID int64, coins int) error
	UseCoins(ctx context.Context, telegramID int64, coins int) error
	AddPremiumTime(ctx context.Context, telegramID int64, minutes int) error
	GetAllUsers(ctx context.Context) ([]*User, error)
}

type IConversionStorage interface {
	Create(ctx context.Context, conv *Conversion) error
	UpdateStatus(ctx context.Context, id string, status string, errorMsg string) error
	GetByUserID(ctx context.Context, userID string) ([]*Conversion, error)
	CountTodayByUserID(ctx context.Context, userID string) (int, error)
}

type IUsageStorage interface {
	RecordUsage(ctx context.Context, usage *APIUsage) error
	GetMonthlyUsage(ctx context.Context, userID string) (float64, error)
}

type User struct {
	ID               string
	TelegramID       int64
	Username         string
	FirstName        string
	LastName         string
	LanguageCode     string
	Role             string
	IsBlocked        bool
	IsPremium        bool
	Stars            int
	Streak           int
	MaxStreak        int
	LastActiveDate   *time.Time
	TotalConversions int
	MonthlyUsageUSD  float64
	UsageLimitUSD    float64
	RemainingSeconds int
	LastBonusDate    *time.Time
	CoinBalance      int
	PremiumUntil     *time.Time
	CreatedAt        time.Time
}

type Conversion struct {
	ID           string
	UserID       string
	Type         string
	InputFileID  string
	OutputFileID string
	InputText    string
	OutputText   string
	Status       string
	ErrorMessage string
	CreatedAt    time.Time
}

type APIUsage struct {
	ID                   string
	UserID               string
	AudioDurationSeconds int
	CostUSD              float64
	DetectedLanguage     string
	CreatedAt            time.Time
}
