package main

import (
	"log/slog"

	"net/http"

	"github.com/yordanos-habtamu/payment-gateway/internal/config"
	"github.com/yordanos-habtamu/payment-gateway/internal/db"
	"github.com/yordanos-habtamu/payment-gateway/internal/payments"
	"github.com/yordanos-habtamu/payment-gateway/internal/queue"

	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	postgresDB := db.Connect(cfg.DBURL)
	repo := payments.NewRepository(postgresDB)

	rabbit, err := queue.Connect(cfg.RabbitMQURL)
	if err != nil {
		slog.Error("failed to connect to rabbitmq", "error", err)
		panic(err)
	}
	defer rabbit.Close()

	service := payments.NewService(repo, rabbit)
	handler := payments.NewHandler(service)

	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())

	// Custom slog middleware
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			stop := time.Now()

			req := c.Request()
			res := c.Response()

			slog.Info("request processed",
				"id", res.Header().Get(echo.HeaderXRequestID),
				"method", req.Method,
				"uri", req.RequestURI,
				"status", res.Status,
				"latency", stop.Sub(start).String(),
			)
			return err
		}
	})

	e.POST("/payments", handler.Create)
	e.GET("/payments/:id", handler.Get)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	// Metrics
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	slog.Info("starting API server", "port", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		slog.Error("server failed", "error", err)
	}
}
