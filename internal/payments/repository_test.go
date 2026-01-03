package payments

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	ctx := context.Background()

	_, b, _, _ := runtime.Caller(0)
	basepath := filepath.Dir(filepath.Dir(filepath.Dir(b)))
	migrationPath := filepath.Join(basepath, "migrations")

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithInitScripts(filepath.Join(migrationPath, "20260101121406_create_payments_table.sql")),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("pgx", connStr)
	require.NoError(t, err)

	return db, func() {
		db.Close()
		pgContainer.Terminate(ctx)
	}
}

func TestRepository_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		p := &Payment{
			Amount:    100.0,
			Currency:  "USD",
			Reference: "ref-1",
		}
		err := repo.Create(ctx, p)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, p.ID)
		assert.NotZero(t, p.CreatedAt)
	})

	t.Run("Unique Violation", func(t *testing.T) {
		p1 := &Payment{Amount: 10.0, Currency: "USD", Reference: "dup"}
		p2 := &Payment{Amount: 20.0, Currency: "USD", Reference: "dup"}

		err := repo.Create(ctx, p1)
		assert.NoError(t, err)

		err = repo.Create(ctx, p2)
		assert.Error(t, err)
		// Check if it's a unique violation (Postgres code 23505)
		assert.Contains(t, err.Error(), "23505")
	})
}

func TestRepository_Concurrency(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()

	p := &Payment{Amount: 100.0, Currency: "USD", Reference: "concurrency-test"}
	err := repo.Create(ctx, p)
	require.NoError(t, err)

	// Simulate two concurrent transactions
	done := make(chan bool)

	go func() {
		tx, _ := db.BeginTx(ctx, nil)
		_, err := repo.GetForUpdate(ctx, tx, p.ID)
		assert.NoError(t, err)
		time.Sleep(1 * time.Second) // Hold the lock
		tx.Commit()
		done <- true
	}()

	time.Sleep(200 * time.Millisecond) // Ensure first tx starts

	start := time.Now()
	tx2, _ := db.BeginTx(ctx, nil)
	_, err = repo.GetForUpdate(ctx, tx2, p.ID)
	assert.NoError(t, err)
	duration := time.Since(start)
	tx2.Commit()

	assert.GreaterOrEqual(t, duration.Seconds(), 0.5, "Second transaction should have waited for the first one")
	<-done
}
