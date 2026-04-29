package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/stannisl/wb-comment-tree/internal/config"
	"github.com/stannisl/wb-comment-tree/internal/infrastructure/postgres"
	"golang.org/x/sync/errgroup"
)

type App struct {
	logger      *slog.Logger
	cfg         *config.Config
	diContainer *diContainer
	server      *http.Server
}

func (a *App) Run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		a.logger.Info("Starting server", "host", a.cfg.ServerAddr())
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		return a.Close(ctx)
	})

	return g.Wait()
}

func New(ctx context.Context, logger *slog.Logger, cfg *config.Config) (*App, error) {
	a := &App{
		cfg:         cfg,
		diContainer: newDIContainer(ctx, logger, cfg),
		logger:      logger,
	}

	a.initServer()

	return a, nil
}

func (a *App) initServer() {
	a.server = &http.Server{
		Addr:    a.cfg.ServerAddr(),
		Handler: a.diContainer.Handler(),
	}
}

func (a *App) Close(ctx context.Context) error {
	a.logger.Info("Started graceful shutdown", "timeout", fmt.Sprintf("%fs", a.cfg.ShutdownTimeout().Seconds()))
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout())
	defer cancel()

	a.logger.Info("Stop accepting connections")
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}
	a.logger.Info("Stop accepting connections successfully")

	a.logger.Info("Closing db connection")
	if err := postgres.Close(ctx, a.diContainer.DB()); err != nil {
		return err
	}
	a.logger.Info("Closing db connection successfully")

	return nil
}
