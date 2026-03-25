package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
	log  *slog.Logger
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

func NewStorage(ctx context.Context, cfg Config, log *slog.Logger) (*Storage, error) {
	connString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.Username,
		cfg.Password,
		cfg.Database,
		cfg.SSLMode,
	)

	log = log.With(slog.String("host", cfg.Host), slog.String("port", cfg.Port))
	log.Info("connecting to postgreSQL...")

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Error("failed to parse config", slog.String("error", err.Error()))
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Error("failed to connect to postgres", slog.String("error", err.Error()))
		return nil, err
	}

	pool.Config().MaxConns = int32(cfg.MaxConnections)
	pool.Config().MaxConnLifetime = cfg.MaxConnLifetime

	var pingErr error
	for i := range cfg.MaxRetries {
		log.Info("trying to connect to postgres...")
		pingErr = pool.Ping(ctx)
		if pingErr == nil {
			log.Info("connected to postgres...")
			return &Storage{pool: pool}, nil
		}

		log.Warn("postgres ping failed, retrying",
			slog.Int(
				"attempt",
				i+1,
			),
			slog.String(
				"err",
				pingErr.Error(),
			))

		select {
		case <-ctx.Done():
			log.Error("failed to connect to postgres...", slog.String("error", ctx.Err().Error()))
			return nil, ctx.Err()
		case <-time.After(cfg.RetryInterval):
		}

	}

	return nil, fmt.Errorf("failed to connect to database: %w", pingErr)
}
