# Payment Gateway

A production-ready payment gateway service built with Go, featuring asynchronous payment processing with guaranteed idempotency.

## Architecture

- **API Service**: Echo-based REST API for payment creation and status retrieval
- **Worker Service**: RabbitMQ consumer for asynchronous payment processing
- **PostgreSQL**: Persistent storage with row-level locking for idempotency
- **RabbitMQ**: Message queue for reliable async processing
- **Prometheus**: Metrics and observability

## Features

- ✅ Idempotent payment processing (SELECT FOR UPDATE)
- ✅ Asynchronous processing with RabbitMQ
- ✅ Comprehensive test coverage (unit + integration)
- ✅ Prometheus metrics
- ✅ Structured logging with slog
- ✅ Docker & Docker Compose support
- ✅ Graceful shutdown
- ✅ Retry logic with exponential backoff

## Quick Start

### Using Docker Compose (Recommended)

```bash
# Copy environment file
cp .env.example .env

# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Using Makefile

```bash
# Build images
make build

# Start services
make up

# View logs
make logs

# Stop services
make down

# Run tests
make test
```

### Local Development

```bash
# Install dependencies
go mod download

# Run migrations
psql -U user -d paymentdb -f migrations/20260101121406_create_payments_table.sql

# Run API
go run cmd/api/main.go

# Run Worker (in another terminal)
go run cmd/worker/main.go
```

## API Endpoints

### Create Payment
```bash
POST /payments
Content-Type: application/json

{
  "amount": 100.50,
  "currency": "USD",
  "reference": "unique-ref-123"
}

Response: 201 Created
{
  "id": "uuid",
  "status": "PENDING"
}
```

### Get Payment Status
```bash
GET /payments/{id}

Response: 200 OK
{
  "id": "uuid",
  "amount": 100.50,
  "currency": "USD",
  "reference": "unique-ref-123",
  "status": "SUCCESS",
  "created_at": "2026-01-01T12:00:00Z",
  "updated_at": "2026-01-01T12:00:05Z"
}
```

### Health Check
```bash
GET /health

Response: 200 OK
```

### Metrics
```bash
GET /metrics

Response: Prometheus metrics
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run integration tests
go test -v ./internal/payments/... -tags=integration

# Run specific test
go test -v ./internal/payments -run TestRepository_Create
```

## Monitoring

### RabbitMQ Management UI
- URL: http://localhost:15672
- Username: guest
- Password: guest

### Prometheus Metrics
- URL: http://localhost:8080/metrics

Available metrics:
- `payments_created_total`: Total payments created
- `payments_processed_total{status="SUCCESS|FAILED"}`: Total payments processed
- `queue_publish_errors`: Total queue publish errors

## Database Schema

```sql
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    currency VARCHAR(3) NOT NULL CHECK (currency IN ('ETB', 'USD')),
    reference VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## Environment Variables

See `.env.example` for all available configuration options.

## Project Structure

```
payment-gateway/
├── cmd/
│   ├── api/main.go          # API server entry point
│   └── worker/main.go       # Worker entry point
├── internal/
│   ├── config/              # Configuration
│   ├── db/                  # Database connection
│   ├── observability/       # Prometheus metrics
│   ├── payments/            # Payment domain logic
│   │   ├── handler.go       # HTTP handlers
│   │   ├── service.go       # Business logic
│   │   ├── repository.go    # Data access
│   │   ├── model.go         # Domain models
│   │   ├── repository_test.go
│   │   └── integration_test.go
│   ├── queue/               # RabbitMQ client
│   └── worker/              # Message processor
├── migrations/              # SQL migrations
├── docker-compose.yml
├── Dockerfile.api
├── Dockerfile.worker
├── Makefile
└── go.mod
```

## Troubleshooting

### Worker not consuming messages
1. Check RabbitMQ is running: `docker-compose ps`
2. Check worker logs: `docker-compose logs worker`
3. Verify queue exists: RabbitMQ UI → Queues
4. Check connection: `docker-compose exec worker sh`

### Payments stuck in PENDING
1. Check worker is running: `docker-compose ps worker`
2. Check for errors: `docker-compose logs worker`
3. Verify message in queue: RabbitMQ UI
4. Check database locks: `SELECT * FROM pg_locks;`

### Database connection issues
1. Check postgres is healthy: `docker-compose ps postgres`
2. Verify credentials in `.env`
3. Test connection: `docker-compose exec postgres psql -U user -d paymentdb`

## License

MIT
