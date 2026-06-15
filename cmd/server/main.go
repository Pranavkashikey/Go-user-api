package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/user/go-user-api/config"
	"github.com/user/go-user-api/internal/handler"
	"github.com/user/go-user-api/internal/logger"
	"github.com/user/go-user-api/internal/repository"
	"github.com/user/go-user-api/internal/routes"
	"github.com/user/go-user-api/internal/service"
)

func main() {
	// ── Config ────────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// ── Logger ────────────────────────────────────────────────────────────────
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	if err := logger.Init(env); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync()
	l := logger.Get()

	// ── Database ──────────────────────────────────────────────────────────────
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		l.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		l.Fatal("failed to ping database", zap.Error(err))
	}
	l.Info("connected to database", zap.String("host", cfg.DBHost), zap.String("db", cfg.DBName))

	// ── Wire dependencies ─────────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo, l)
	userHandler := handler.NewUserHandler(userSvc, l)

	// ── Fiber app ─────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:      "go-user-api",
		ErrorHandler: customErrorHandler(l),
	})

	// Built-in panic recovery
	app.Use(recover.New())

	// Routes
	routes.Register(app, userHandler)

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.ServerPort)
		l.Info("starting server", zap.String("addr", addr))
		if err := app.Listen(addr); err != nil {
			l.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	l.Info("shutting down server...")
	if err := app.Shutdown(); err != nil {
		l.Error("shutdown error", zap.Error(err))
	}
	l.Info("server stopped")
}

// customErrorHandler converts unhandled Fiber errors into a consistent JSON
// envelope so the client always receives { "error": "..." }.
func customErrorHandler(l *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}
		l.Error("unhandled error", zap.Int("status", code), zap.Error(err))
		return c.Status(code).JSON(fiber.Map{"error": err.Error()})
	}
}
