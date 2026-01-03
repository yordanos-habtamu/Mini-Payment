package main

import (
	"context"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/yordanos-habtamu/payment-gateway/internal/config"
	"github.com/yordanos-habtamu/payment-gateway/internal/db"
	"github.com/yordanos-habtamu/payment-gateway/internal/payments"
	"github.com/yordanos-habtamu/payment-gateway/internal/queue"
	"github.com/yordanos-habtamu/payment-gateway/internal/worker"
)

func main() {
	fmt.Println("Worker starting...")
	cfg := config.Load()

	postgresDB := db.Connect(cfg.DBURL)
	repo := payments.NewRepository(postgresDB)

	rabbit, err := queue.Connect(cfg.RabbitMQURL)
	if err != nil {
		slog.Error("failed to connect rabbitmq", "error", err)
		panic(err)
	}
	defer rabbit.Close()

	msgs, err := rabbit.Consume()
	if err != nil {
		slog.Error("failed to register consumer", "error", err)
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("worker started")

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					slog.Error("message channel closed")
					return
				}

				if err := worker.Process(ctx, msg, repo); err != nil {
					slog.Error("processing failed", "error", err)
				}
			}
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down worker...")
	time.Sleep(1 * time.Second) // allow in-flight processing
	slog.Info("worker stopped")
}
