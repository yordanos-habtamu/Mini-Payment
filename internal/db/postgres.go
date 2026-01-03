package db

import (
"context"
"database/sql"
"log/slog"
"time"
_ "github.com/jackc/pgx/v5/stdlib"
)
func Connect(dsn string) *sql.DB {
db, err := sql.Open("pgx", dsn)
if err != nil {
slog.Error("failed to open db", "error", err)
panic(err)
}
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(25)
db.SetConnMaxLifetime(5 * time.Minute)
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := db.PingContext(ctx); err != nil {
slog.Error("failed to ping db", "error", err)
panic(err)
}
return db
}