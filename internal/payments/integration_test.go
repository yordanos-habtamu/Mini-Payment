package payments_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/yordanos-habtamu/payment-gateway/internal/payments"
	"github.com/yordanos-habtamu/payment-gateway/internal/queue"
	"github.com/yordanos-habtamu/payment-gateway/internal/worker"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestIntegration_Flow(t *testing.T) {
	ctx := context.Background()

	// 1. Setup Postgres
	pgContainer, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp").WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)
	defer pgContainer.Terminate(ctx)

	pgConnStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")
	db, _ := sql.Open("pgx", pgConnStr)

	// Run migrations (simplified for test)
	_, err = db.Exec(`
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		CREATE TABLE payments (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			amount NUMERIC(12,2) NOT NULL,
			currency VARCHAR(3) NOT NULL,
			reference VARCHAR(255) NOT NULL UNIQUE,
			status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	require.NoError(t, err)

	// 2. Setup RabbitMQ
	rmqContainer, err := rabbitmq.Run(ctx, "rabbitmq:3-management-alpine")
	require.NoError(t, err)
	defer rmqContainer.Terminate(ctx)

	rmqURL, _ := rmqContainer.AmqpURL(ctx)
	rabbit, _ := queue.Connect(rmqURL)
	defer rabbit.Close()

	// 3. Setup App
	repo := payments.NewRepository(db)
	service := payments.NewService(repo, rabbit)
	handler := payments.NewHandler(service)
	e := echo.New()

	// 4. Test Create Payment
	reqBody := `{"amount": 99.99, "currency": "USD", "reference": "int-test-1"}`
	req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(reqBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err = handler.Create(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	paymentID := resp["id"].(string)

	// 5. Verify Message in Queue and Process
	msgs, _ := rabbit.Consume()

	// Wait for message to arrive
	var msg amqp091.Delivery
	select {
	case msg = <-msgs:
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for message")
	}

	err = worker.Process(ctx, msg, repo)
	assert.NoError(t, err)

	// 6. Verify Status Update
	p, _ := repo.GetByID(ctx, uuid.MustParse(paymentID))
	assert.Contains(t, []payments.PaymentStatus{payments.PaymentSuccess, payments.PaymentFailed}, p.Status)

	// 7. Test Idempotency: Process same message again
	err = worker.Process(ctx, msg, repo)
	assert.NoError(t, err)

	p2, _ := repo.GetByID(ctx, uuid.MustParse(paymentID))
	assert.Equal(t, p.Status, p2.Status)
	assert.Equal(t, p.UpdatedAt, p2.UpdatedAt, "Status/UpdatedAt should not have changed")
}
