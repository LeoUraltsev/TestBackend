package postgres

import (
	"context"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txManager struct {
	pool *pgxpool.Pool
}

func NewTxStorage(s *Storage) *txManager {
	return &txManager{
		pool: s.pool,
	}
}

// todo: сейчас уровень транзакции по умолчанию, доделать чтобы можно было прокинуть уровень транзакции
func (t *txManager) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := t.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	ctxWithTx := context.WithValue(ctx, contextutil.TxContextKey{}, tx)

	err = fn(ctxWithTx)
	if err != nil {
		tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}
