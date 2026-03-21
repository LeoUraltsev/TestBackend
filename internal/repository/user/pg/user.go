package pg

import (
	"context"
	"fmt"
	"time"

	userDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
type UserRepository struct {
	db db
}

func NewUserRepository(db db) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Save(ctx context.Context, user *userDomain.User) error {
	q := `INSERT INTO users (id, email, role, created_at) 
		VALUES ($1, $2, $3, $4) 
		ON CONFLICT DO NOTHING`

	_, err := r.db.Exec(ctx, q, user.ID(), user.Email(), user.Role(), time.Now())
	if err != nil {
		return fmt.Errorf("could not create user: %w", err)
	}

	return nil
}
