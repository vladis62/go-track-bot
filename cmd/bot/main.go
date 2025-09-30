package main

import (
	"flag"
	"github.com/es-debug/backend-academy-2024-go-template/internal/bot"
	"github.com/es-debug/backend-academy-2024-go-template/internal/config"
	"github.com/es-debug/backend-academy-2024-go-template/internal/database"
	"github.com/es-debug/backend-academy-2024-go-template/internal/flow"
	"github.com/es-debug/backend-academy-2024-go-template/internal/logger"
	"github.com/es-debug/backend-academy-2024-go-template/internal/repository"
	"github.com/es-debug/backend-academy-2024-go-template/internal/service"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("c", "./cmd/bot/config.yaml", "path to bot")
	flag.Parse()

	logger := logger.GetLogger()

	cfg := &config.Config{}

	err := config.GetConfiguration(*configPath, cfg)
	if err != nil {
		logger.Fatal("failed get configuration", zap.String("reason", err.Error()))
	}

	logger.Info("configured", zap.Any("config", cfg))

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to DB", zap.String("reason", err.Error()))
	}
	logger.Info("success connected to database")

	repo := repository.Init(db)
	svc := service.Init(repo)
	flows := flow.Init(svc)

	bot := bot.Init(cfg, &logger, flows, svc, repo)

	bot.Run()
}
