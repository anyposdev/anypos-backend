package http

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type Server struct {
	echo *echo.Echo
	port string
	log  *zap.Logger
}

func NewServer(log *zap.Logger) *Server {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Built-in middleware
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestID())

	return &Server{
		echo: e,
		port: "8080",
		log:  log,
	}
}

func (s *Server) Echo() *echo.Echo {
	return s.echo
}

func (s *Server) SetPort(port string) {
	s.port = port
}

func (s *Server) Start() error {
	s.log.Info("starting server", zap.String("port", s.port))

	go func() {
		if err := s.echo.Start(":" + s.port); err != nil && err != http.ErrServerClosed {
			s.log.Fatal("server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	s.log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.echo.Shutdown(ctx)
}
