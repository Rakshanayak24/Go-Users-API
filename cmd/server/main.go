package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/example/go-users-api/config"
	db "github.com/example/go-users-api/db/sqlc"
	"github.com/example/go-users-api/internal/handler"
	"github.com/example/go-users-api/internal/logger"
	"github.com/example/go-users-api/internal/middleware"
	"github.com/example/go-users-api/internal/repository"
	"github.com/example/go-users-api/internal/routes"
	"github.com/example/go-users-api/internal/service"
	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	// ── Config ──────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	// ── Logger ──────────────────────────────────────────────────────────
	logger.Init(cfg.Env)
	defer logger.Sync()
	log := logger.Get()

	// ── Database ────────────────────────────────────────────────────────
	sqlDB, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		log.Fatal("failed to open db connection", zap.Error(err))
	}
	defer sqlDB.Close()

	if err = sqlDB.Ping(); err != nil {
		log.Fatal("failed to ping db", zap.Error(err))
	}
	log.Info("database connected", zap.String("host", cfg.DBHost), zap.String("db", cfg.DBName))

	// ── Layers ──────────────────────────────────────────────────────────
	queries := db.New(sqlDB)
	repo := repository.New(queries)
	svc := service.New(repo, log)
	h := handler.New(svc, log)

	// ── Fiber app ───────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:      "go-users-api",
		ErrorHandler: customErrorHandler(log),
	})

	app.Use(middleware.Recover(log))
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(log))

	routes.Register(app, h)

	// ── Graceful shutdown ───────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := ":" + cfg.Port
		log.Info("server starting", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	log.Info("shutting down server…")
	if err := app.Shutdown(); err != nil {
		log.Error("shutdown error", zap.Error(err))
	}
	log.Info("server stopped")
}

func customErrorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}
		log.Error("unhandled error", zap.Int("status", code), zap.Error(err))
		return c.Status(code).JSON(fiber.Map{"error": err.Error()})
	}
}
