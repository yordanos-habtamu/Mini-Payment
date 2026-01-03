package config
import (
    "log/slog"
    "os"

    "github.com/joho/godotenv"      // Add this
    "github.com/kelseyhightower/envconfig"
)

type Config struct {
    Port        string `envconfig:"PORT" default:"8080"`
    DBURL       string `envconfig:"DATABASE_URL" required:"true"`
    RabbitMQURL string `envconfig:"RABBITMQ_URL" required:"true"`
}

func Load() *Config {
    // Load .env if it exists (ignores error if no file—great for prod)
    _ = godotenv.Load()  // Or godotenv.Load(".env") for explicit path

    var c Config
    if err := envconfig.Process("", &c); err != nil {
        slog.Error("failed to load config", "error", err)
        os.Exit(1)
    }
    return &c
}