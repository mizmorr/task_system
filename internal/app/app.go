package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/mizmorr/task_system/internal/app/adapters/primary/http"
	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/handlers"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql"
	cache "github.com/mizmorr/task_system/internal/app/adapters/secondary/redis"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	"github.com/mizmorr/task_system/internal/app/application/usecases/analytics"
	"github.com/mizmorr/task_system/internal/app/application/usecases/comments"
	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	"github.com/mizmorr/task_system/internal/app/application/usecases/teams"
	"github.com/mizmorr/task_system/internal/app/application/usecases/users"

	"github.com/mizmorr/task_system/internal/app/config"
	"github.com/mizmorr/task_system/internal/pkg/jwt"
	"github.com/mizmorr/task_system/internal/pkg/redis"
	client "github.com/redis/go-redis/v9"
)

type app struct {
	cfg *config.Config
	log *slog.Logger
}

func NewApp(
	cfg *config.Config,
	log *slog.Logger,
) *app {
	return &app{
		cfg: cfg,
		log: log,
	}
}

func (a *app) Run(ctx context.Context) error {
	a.log.Info("Starting application...")

	mysqlAdapter, err := mysql.NewDatabase(ctx, &a.cfg.Db, a.log)
	if err != nil {
		return err
	}
	defer mysqlAdapter.Close()
	redisClient, err := redis.NewClient(
		ctx,
		&client.Options{
			Addr:         a.cfg.Redis.Addr,
			Password:     a.cfg.Redis.Password,
			DB:           a.cfg.Redis.DB,
			PoolSize:     a.cfg.Redis.PoolSize,
			MinIdleConns: a.cfg.Redis.PoolSize / 2,
			DialTimeout:  5 * time.Second,
		},
		a.log,
	)
	if err != nil {
		return err
	}

	cacheAdapter := cache.NewCache(redisClient)

	defer redisClient.Close()

	jwtProvider := jwt.NewClient(a.cfg.JWT.Secret, a.cfg.JWT.TTL)
	authorizer := authz.New(mysqlAdapter)

	usersUsecase := users.NewUseCase(mysqlAdapter, jwtProvider, a.log)

	teamsUsecase := teams.NewUseCase(mysqlAdapter, authorizer, a.log)

	commentsUsecase := comments.NewUseCase(mysqlAdapter, a.log)

	analyticsUsecase := analytics.NewUseCase(mysqlAdapter, authorizer, a.log)

	tasksUsecase := tasks.NewUseCase(mysqlAdapter, authorizer, a.log)
	tasksUsecase.WithCache(cacheAdapter)

	service := handlers.NewService(
		tasksUsecase,
		commentsUsecase,
		teamsUsecase,
		usersUsecase,
		analyticsUsecase,
	)
	api := http.NewApi(
		a.cfg,
		service,
		a.log,
		jwtProvider,
	)

	if err := api.Start(ctx, cacheAdapter); err != nil {
		return err
	}

	return nil
}
