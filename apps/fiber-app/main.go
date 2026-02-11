package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/demo/fiber-app/config"
	"github.com/demo/fiber-app/handlers"
	"github.com/demo/fiber-app/observability"
	"github.com/demo/fiber-app/store"
	"github.com/gofiber/contrib/otelfiber"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()
	logger := observability.InitLogger(cfg.ServiceName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize tracing
	tp, err := observability.InitTracer(ctx, cfg.ServiceName, cfg.OTLPEndpoint)
	if err != nil {
		logger.Warn().Err(err).Msg("failed to initialize tracer, continuing without tracing")
	}

	// Initialize stores
	pg, err := store.NewPostgresStore(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	logger.Info().Msg("connected to postgres")

	redis, err := store.NewRedisStore(cfg.RedisURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to redis")
	}
	logger.Info().Msg("connected to redis")

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			logger.Error().Err(err).Int("status", code).Str("path", c.Path()).Msg("request error")
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(otelfiber.Middleware())
	observability.InitMetrics(app, cfg.ServiceName)

	// Request logging middleware
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		logger.Info().
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", c.Response().StatusCode()).
			Dur("latency", time.Since(start)).
			Msg("request")
		return err
	})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": cfg.ServiceName,
		})
	})

	// Task routes
	taskHandler := handlers.NewTaskHandler(pg, redis, cfg.FastAPIURL, logger)
	api := app.Group("/api")
	api.Get("/tasks", taskHandler.ListTasks)
	api.Get("/tasks/:id", taskHandler.GetTask)
	api.Post("/tasks/:id/complete", taskHandler.CompleteTask)
	api.Get("/stats", taskHandler.GetStats)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
			logger.Fatal().Err(err).Msg("server failed")
		}
	}()

	logger.Info().Str("port", cfg.Port).Msg("fiber app started")

	<-quit
	logger.Info().Msg("shutting down")

	if tp != nil {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			logger.Error().Err(err).Msg("failed to shutdown tracer")
		}
	}

	pg.Pool.Close()
	if err := redis.Close(); err != nil {
		logger.Error().Err(err).Msg("failed to close redis")
	}

	if err := app.Shutdown(); err != nil {
		logger.Error().Err(err).Msg("failed to shutdown server")
	}

	logger.Info().Msg("shutdown complete")
}
