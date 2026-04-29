package app

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"github.com/stannisl/wb-comment-tree/internal/config"
	"github.com/stannisl/wb-comment-tree/internal/infrastructure/postgres"
	commentrepository "github.com/stannisl/wb-comment-tree/internal/repositories/postgres"
	httptransport "github.com/stannisl/wb-comment-tree/internal/transport/http"
	handlers "github.com/stannisl/wb-comment-tree/internal/transport/http/handlers"
	commentusecase "github.com/stannisl/wb-comment-tree/internal/usecase/comment"
	"github.com/wb-go/wbf/dbpg"
)

type lazy[T any] struct {
	once  sync.Once
	value T
}

func (l *lazy[T]) Init(init func() T) T {
	l.once.Do(func() {
		l.value = init()
	})
	return l.value
}

func (l *lazy[T]) InitCtx(ctx context.Context, init func(context.Context) T) T {
	l.once.Do(func() {
		l.value = init(ctx)
	})
	return l.value
}

type diContainer struct {
	ctx    context.Context
	logger *slog.Logger
	config *config.Config

	db lazy[*dbpg.DB]

	commentUsecase lazy[*commentusecase.Service]

	commentRepository lazy[*commentrepository.CommentRepository]

	commentHandler lazy[*handlers.CommentHandler]
	webHandler     lazy[*handlers.WebHandler]

	router lazy[httptransport.Router]
}

func newDIContainer(ctx context.Context, logger *slog.Logger, cfg *config.Config) *diContainer {
	return &diContainer{
		ctx:    ctx,
		logger: logger,
		config: cfg,
	}
}

func (d *diContainer) DB() *dbpg.DB {
	return d.db.InitCtx(d.ctx,
		func(ctx context.Context) *dbpg.DB {
			db, err := postgres.Open(ctx, d.config.DSN())
			if err != nil {
				d.logger.Error("failed to open database", "err", err)
				return nil
			}
			return db
		},
	)
}

func (d *diContainer) CommentService() *commentusecase.Service {
	return d.commentUsecase.Init(func() *commentusecase.Service {
		service := commentusecase.NewService(d.CommentRepository())

		return service
	})
}

func (d *diContainer) WebHandler() *handlers.WebHandler {
	return d.webHandler.Init(func() *handlers.WebHandler {
		handler, err := handlers.NewWebHandler()
		if err != nil {
			d.logger.Error("failed to initialize web handler", "err", err)
		}
		return handler
	})
}

func (d *diContainer) CommentRepository() *commentrepository.CommentRepository {
	return d.commentRepository.Init(func() *commentrepository.CommentRepository {
		return commentrepository.NewCommentRepository(d.DB())
	})
}

func (d *diContainer) CommentHandler() *handlers.CommentHandler {
	return d.commentHandler.Init(func() *handlers.CommentHandler {
		return handlers.NewCommentHandler(d.CommentService())
	})
}

func (d *diContainer) Handler() http.Handler {
	return d.router.Init(
		func() httptransport.Router {
			return httptransport.NewRouter(d.CommentHandler(), d.WebHandler())
		},
	)
}
