package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/stannisl/wb-comment-tree/internal/app"
	"github.com/stannisl/wb-comment-tree/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.LoadConfig()
	err = error(nil)
	if err != nil {
		logger.Error("Невозможно загрузить конфиг", "err=", err.Error())
		os.Exit(1)
	}

	application, err := app.New(context.Background(), logger, cfg)
	if err != nil {
		logger.Error("Невозможно создать приложение", "err=", err.Error())
		os.Exit(1)
	}

	err = application.Run(context.Background())
	if err != nil {
		logger.Error("Error while running app", "err=", err.Error())
		os.Exit(1)
	}
}
