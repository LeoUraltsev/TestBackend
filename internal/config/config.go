package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Addr              string        `env:"HTTP_ADDRESS" env-default:"localhost:8080"`
	PGUSer            string        `env:"POSTGRES_USER" env-default:"user"`
	PGPass            string        `env:"POSTGRES_PASSWORD" env-default:"pass"`
	PGdb              string        `env:"POSTGRES_DB" env-default:"postgres"`
	PGHost            string        `env:"POSTGRES_HOST" env-default:"localhost"`
	PGPort            string        `env:"POSTGRES_PORT" env-default:"5432"`
	PGSSLMode         string        `env:"SSL_MODE" env-default:"disable"`
	PGMaxConnections  int           `env:"MAX_CONNECTIONS" env-default:"10"`
	PGMaxConnLifetime time.Duration `env:"MAX_CONNECTIONS_LIFETIME" env-default:"15m"`
	PGMaxConnRetries  int           `env:"MAX_CONNECTIONS_RETRIES" env-default:"3"`
	PGRetryInterval   time.Duration `env:"MAX_RETRY_INTERVAL" env-default:"30s"`
	JWTTokenSecret    []byte        `env:"JWT_SECRET" env-default:"secret"`
}

func New() (*Config, error) {
	_ = godotenv.Load()
	var cfg Config
	err := cleanenv.ReadEnv(&cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
