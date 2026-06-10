package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ravi-backend/config"
	"ravi-backend/db/sqlc"
	"ravi-backend/internal/handler"
	appLogger "ravi-backend/internal/logger"
	"ravi-backend/internal/middleware"
	"ravi-backend/internal/repository"
	"ravi-backend/internal/routes"
	"ravi-backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	// Load .env file if present
	if err := godotenv.Load(); err != nil {
		fmt.Println("warning: .env file not found, using system environment variables")
	}

	cfg := config.Load()

	logger, err := appLogger.New(cfg.AppEnv)
	if err != nil {
		panic(fmt.Sprintf("create logger: %v", err))
	}
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("connect database", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("ping database", zap.Error(err))
	}

	queries := sqlc.New(pool)

	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, logger)

	app := fiber.New(fiber.Config{
		AppName:      "ravi-backend",
		ErrorHandler: errorHandler(logger),
	})

	app.Use(middleware.RequestID())
	app.Use(recover.New())
	app.Use(middleware.RequestLogger(logger))

	routes.Register(app, userHandler)

	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			logger.Fatal("start server", zap.Error(err))
		}
	}()

	logger.Info("server started",
		zap.String("port", cfg.Port),
		zap.String("environment", cfg.AppEnv),
	)

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), fiberShutdownTimeout)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("shutdown server", zap.Error(err))
	}
}

const fiberShutdownTimeout = 10 * time.Second

func errorHandler(logger *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		message := "internal server error"

		if fiberErr, ok := err.(*fiber.Error); ok {
			code = fiberErr.Code
			message = fiberErr.Message
		}

		logger.Error(
			"request failure",
			zap.Error(err),
			zap.Int("status", code),
		)

		return c.Status(code).JSON(fiber.Map{
			"error": message,
		})
	}
}