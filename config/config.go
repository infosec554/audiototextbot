package config

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cast"
)

type Config struct {
	ServiceName string
	LoggerLevel string

	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string

	TelegramBotToken  string
	AdminTelegramID   int64
	RequiredChannelID int64

	DailyFreeLimit int
	MaxFileSizeMB  int

	OpenAIAPIKey string
	GotenbergURL string
}

func Load() Config {
	_ = godotenv.Load(".env")

	cfg := Config{}

	// App & Log
	cfg.ServiceName = cast.ToString(getOrReturnDefault("SERVICE_NAME", "audiototextbot"))
	cfg.LoggerLevel = cast.ToString(getOrReturnDefault("LOGGER_LEVEL", "debug"))

	// Database
	cfg.PostgresHost = cast.ToString(getOrReturnDefault("POSTGRES_HOST", "localhost"))
	cfg.PostgresPort = cast.ToString(getOrReturnDefault("POSTGRES_PORT", "5432"))
	cfg.PostgresUser = cast.ToString(getOrReturnDefault("POSTGRES_USER", "postgres"))
	cfg.PostgresPassword = cast.ToString(getOrReturnDefault("POSTGRES_PASSWORD", "1234"))
	cfg.PostgresDB = cast.ToString(getOrReturnDefault("POSTGRES_DB", "audiototextbot"))

	// Telegram Bot
	cfg.TelegramBotToken = cast.ToString(getOrReturnDefault("TELEGRAM_BOT_TOKEN", ""))
	cfg.AdminTelegramID = cast.ToInt64(getOrReturnDefault("ADMIN_TELEGRAM_ID", 0))
	cfg.RequiredChannelID = cast.ToInt64(getOrReturnDefault("REQUIRED_CHANNEL_ID", 0))

	// Limits
	cfg.DailyFreeLimit = cast.ToInt(getOrReturnDefault("DAILY_FREE_LIMIT", 2))
	cfg.MaxFileSizeMB = cast.ToInt(getOrReturnDefault("MAX_FILE_SIZE_MB", 20))

	// OpenAI
	cfg.OpenAIAPIKey = cast.ToString(getOrReturnDefault("OPENAI_API_KEY", ""))
	cfg.GotenbergURL = cast.ToString(getOrReturnDefault("GOTENBERG_URL", "http://localhost:3000"))

	return cfg
}

func getOrReturnDefault(key string, defaultValue any) any {
	value := os.Getenv(key)
	if value != "" {
		return value
	}
	return defaultValue
}
