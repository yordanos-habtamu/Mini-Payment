package payments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/yordanos-habtamu/payment-gateway/internal/observability"
)

type Service struct {
	repo   *Repository
	rabbit RabbitMQPublisher // interface for testability
}

type RabbitMQPublisher interface {
	Publish(ctx context.Context, paymentID string) error
}

func NewService(repo *Repository, rabbit RabbitMQPublisher) *Service {
	return &Service{repo: repo, rabbit: rabbit}
}
func (s *Service) CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*Payment, error) {
	fmt.Println("Starting CreatePayment for reference:", req.Reference)
	payment := &Payment{
		ID:        uuid.New(), // Don't forget to set ID!
		Amount:    req.Amount,
		Currency:  req.Currency,
		Reference: req.Reference,
		Status:    PaymentPending,
		CreatedAt: time.Now().UTC(),
	}

	// Use parent context with timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Start transaction
	fmt.Println("Starting transaction for payment:", payment.ID)
	tx, err := s.repo.db.BeginTx(ctx, nil)
	if err != nil {
		fmt.Println("Failed to start transaction:", err)
		return nil, err
	}
	defer func() {
		if err != nil {
			fmt.Println("Rolling back transaction")
			tx.Rollback()
		}
	}()

	fmt.Println("Calling repo.Create")
	if err = s.repo.Create(ctx, payment); err != nil {
		fmt.Println("repo.Create failed:", err)
		return nil, err
	}

	// Critical: Publish synchronously within transaction scope
	// This ensures "create + queue" is atomic from client perspective
	fmt.Println("Publishing to RabbitMQ for payment:", payment.ID)
	if err = s.rabbit.Publish(ctx, payment.ID.String()); err != nil {
		slog.Error("failed to publish payment message",
			"payment_id", payment.ID,
			"error", err)
		observability.QueuePublishErrors.Inc()

		// Do NOT commit DB if publish fails
		fmt.Println("Publish failed, not committing")
		return nil, errors.New("failed to queue payment for processing")
	}

	// Only commit if both DB insert AND publish succeed
	fmt.Println("Committing transaction")
	if err = tx.Commit(); err != nil {
		fmt.Println("Commit failed:", err)
		return nil, err
	}

	observability.PaymentsCreated.Inc()
	slog.Info("payment created and queued successfully", "payment_id", payment.ID)

	return payment, nil
}

func (s *Service) GetPayment(ctx context.Context, id uuid.UUID) (*Payment, error) {
	return s.repo.GetByID(ctx, id)
}
