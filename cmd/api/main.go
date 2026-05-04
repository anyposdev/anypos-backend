package main

import (
	"log"
	"strconv"

	"github.com/anyposdev/anypos-backend/config"
	httpadapter "github.com/anyposdev/anypos-backend/internal/adapters/http"
	"github.com/anyposdev/anypos-backend/internal/adapters/http/handler"
	httpmiddleware "github.com/anyposdev/anypos-backend/internal/adapters/http/middleware"
	gormrepo "github.com/anyposdev/anypos-backend/internal/adapters/persistence/gorm"
	"github.com/anyposdev/anypos-backend/internal/application/todo"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	gormdb "gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Logger
	logger, err := zap.NewDevelopment()
	if cfg.Server.Env == "production" {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync()

	// Database
	db, err := gormdb.Open(postgres.Open(cfg.DB.DSN()), &gormdb.Config{})
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("failed to get underlying sql db", zap.Error(err))
	}
	sqlDB.SetMaxOpenConns(cfg.DB.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DB.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DB.ConnMaxLifetime)

	// Repositories
	todoRepo := gormrepo.NewTodoRepository(db)

	// Services
	todoService := todo.NewService(todoRepo)

	// HTTP Server
	server := httpadapter.NewServer(logger)
	server.SetPort(strconv.Itoa(cfg.Server.Port))

	// Middleware
	loggerMiddleware := httpmiddleware.NewLoggerMiddleware(logger)
	errorHandler := httpmiddleware.NewErrorHandler(logger)

	server.Echo().HTTPErrorHandler = errorHandler.Handle
	server.Echo().Use(loggerMiddleware.Handle)

	// Handlers + Routes
	todoHandler := handler.NewTodoHandler(todoService)
	todoHandler.RegisterRoutes(server.Echo())

	// Health check
	server.Echo().GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	if err := server.Start(); err != nil {
		logger.Fatal("server error", zap.Error(err))
	}
}
