package http

import (
	"context"
	_ "embed"
	"log/slog"
	"net"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/handlers"
	mw "github.com/mizmorr/task_system/internal/app/adapters/primary/http/middleware"
	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/swagger"
	"github.com/mizmorr/task_system/internal/app/config"
	"github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/jwt"
	"github.com/mizmorr/task_system/specs"
	"github.com/prometheus/client_golang/prometheus"
)

type api struct {
	config *config.Config
	facade handlers.Service
	log    *slog.Logger
	jwt    *jwt.Client
}

func NewApi(
	config *config.Config,
	facade handlers.Service,
	log *slog.Logger,
	jwt *jwt.Client,
) *api {
	return &api{
		config: config,
		facade: facade,
		log:    log,
		jwt:    jwt,
	}
}

func (h *api) Start(ctx context.Context, limiter mw.Limiter) error {
	app := echo.New()

	meter, meterShutdown, err := mw.SetupMeterProvider(prometheus.DefaultRegisterer)
	if err != nil {
		return err
	}
	defer meterShutdown(context.Background())

	app.Use(middleware.Recover())
	app.Use(middleware.RequestLogger())

	router, err := httpapi.NewServer(
		handlers.New(h.facade),
		mw.NewAuthMiddleware(h.jwt),
		httpapi.WithMeterProvider(meter),
		httpapi.WithMiddleware(mw.RateLimit(limiter)),
		httpapi.WithErrorHandler(handlers.NewErrorHandler().HandleError),
	)
	if err != nil {
		return err
	}

	app.Any("/api/v1/*", echo.WrapHandler(router))
	app.FileFS("/swagger", "index.html", swagger.UI)

	app.GET("/openapi.yaml", func(c *echo.Context) error {
		return c.String(200, string(specs.Spec))
	})

	sc := echo.StartConfig{
		Address:         net.JoinHostPort(h.config.Host, h.config.Port),
		GracefulTimeout: h.config.ShutdownTimeout,
	}

	return sc.Start(ctx, app)
}
