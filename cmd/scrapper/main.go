package main

import (
	"flag"
	"github.com/es-debug/backend-academy-2024-go-template/internal/config"
	"github.com/es-debug/backend-academy-2024-go-template/internal/database"
	"github.com/es-debug/backend-academy-2024-go-template/internal/logger"
	"go.uber.org/zap"
	"net/http"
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

	_, err = database.NewPostgresDB(cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to DB", zap.String("reason", err.Error()))
	}
	logger.Info("success connected to database")

	if err := http.ListenAndServe(cfg.Server.Host+cfg.Server.Port, nil); err != nil {
		logger.Fatal("failed start http server", zap.String("commandErrors", err.Error()))
	}
}
