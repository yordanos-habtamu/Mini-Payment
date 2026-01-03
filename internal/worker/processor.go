package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/yordanos-habtamu/payment-gateway/internal/observability"
	"github.com/yordanos-habtamu/payment-gateway/internal/payments"

	amqp "github.com/rabbitmq/amqp091-go"
)

type payload struct {
	PaymentID string `json:"payment_id"`
}

func Process(ctx context.Context, msg amqp.Delivery, repo *payments.Repository) error {
	fmt.Println("Worker received message:", string(msg.Body))
	var p payload
	if err := json.Unmarshal(msg.Body, &p); err != nil {
		fmt.Println("Failed to unmarshal message:", err)
		slog.Error("invalid message", "error", err)
		return msg.Nack(false, false)
	}

	id, err := uuid.Parse(p.PaymentID)
	if err != nil {
		fmt.Println("Failed to parse payment ID:", p.PaymentID, err)
		slog.Error("invalid payment id", "error", err)
		return msg.Nack(false, false)
	}

	fmt.Println("Processing payment:", id)
	slog.Info("processing payment", "payment_id", id)

	fmt.Println("Starting transaction")
	tx, err := repo.BeginTx(ctx, nil)
	if err != nil {
		fmt.Println("Failed to start transaction:", err)
		return msg.Nack(false, true)
	}
	defer tx.Rollback()

	fmt.Println("Selecting payment for update:", id)
	payment, err := repo.GetForUpdate(ctx, tx, id)
	if err != nil {
		fmt.Println("Failed to get payment for update:", err)
		return msg.Nack(false, true)
	}

	// ---- FIX #1 & #2: Handle nil + ACK explicitly ----
	if payment == nil {
		fmt.Println("Payment not found, acking message:", id)
		slog.Warn("payment not found, acking message", "payment_id", id)
		_ = tx.Commit()
		fmt.Println("Message acknowledged (not found)")
		return msg.Ack(false)
	}

	fmt.Println("Selected payment:", payment.ID, "Status:", payment.Status)
	if payment.Status != payments.PaymentPending {
		fmt.Println("Payment already processed, skipping:", payment.ID, "Status:", payment.Status)
		slog.Info(
			"payment already processed, acking message",
			"payment_id", id,
			"status", payment.Status,
		)
		_ = tx.Commit()
		fmt.Println("Message acknowledged (already processed)")
		return msg.Ack(false)
	}
	// -------------------------------------------------

	// Simulate processing
	fmt.Println("Simulating processing for payment:", payment.ID)
	time.Sleep(500 * time.Millisecond)
	newStatus := payments.PaymentSuccess
	if rand.Intn(2) == 0 {
		newStatus = payments.PaymentFailed
	}
	fmt.Println("New status:", newStatus)

	fmt.Println("Updating payment status to:", newStatus)
	if err := repo.UpdateStatus(ctx, tx, id, newStatus); err != nil {
		fmt.Println("Failed to update status:", err)
		return msg.Nack(false, true)
	}

	fmt.Println("Committing transaction")
	if err := tx.Commit(); err != nil {
		fmt.Println("Commit failed:", err)
		slog.Error("commit failed", "error", err)
		return msg.Nack(false, true)
	}

	observability.PaymentsProcessed.WithLabelValues(string(newStatus)).Inc()

	slog.Info("payment processed", "payment_id", id, "new_status", newStatus)
	fmt.Println("Message acknowledged")
	return msg.Ack(false)
}
