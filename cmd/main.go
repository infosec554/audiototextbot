package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"audiototextbot/bot"
	"audiototextbot/config"
	"audiototextbot/pkg/logger"
	"audiototextbot/storage/postgres"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.ServiceName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pgStore, err := postgres.New(ctx, cfg, log)
	if err != nil {
		log.Error("failed to connect to database", logger.Error(err))
		return
	}
	defer pgStore.Close()

	// Bot
	tgBot, err := bot.New(cfg, log, pgStore)
	if err != nil {
		log.Error("failed to create bot", logger.Error(err))
		return
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("Bot started")
		tgBot.Start(ctx)
	}()

	<-quit
	log.Info("Shutting down...")
	cancel()
}
