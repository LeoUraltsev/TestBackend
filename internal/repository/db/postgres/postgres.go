package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
}

func (s *Storage) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return s.pool.Exec(ctx, sql, args...)
}

func (s *Storage) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return s.pool.Query(ctx, sql, args...)
}

func (s *Storage) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return s.pool.QueryRow(ctx, sql, args...)
}

type Config struct {
	Username        string
	Password        string
	Host            string
	Port            string
	Database        string
	SSLMode         string
	MaxConnections  int
	MaxConnLifetime time.Duration
	MaxRetries      int
	RetryInterval   time.Duration
}

func NewStorage(ctx context.Context, cfg Config) (*Storage, error) {
	connString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.Username,
		cfg.Password,
		cfg.Database,
		cfg.SSLMode,
	)

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	pool.Config().MaxConns = int32(cfg.MaxConnections)
	pool.Config().MaxConnLifetime = cfg.MaxConnLifetime

	var pingErr error
	for range cfg.MaxRetries {
		pingErr = pool.Ping(ctx)
		if pingErr == nil {
			return &Storage{pool: pool}, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(cfg.RetryInterval):
		}

	}

	return nil, fmt.Errorf("failed to connect to database: %w", pingErr)
}
