package slog

import (
	"context"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repository struct {
	db db
}

func NewRepository(db db) *Repository {
	return &Repository{db: db}
}

func (r Repository) SaveAll(ctx context.Context, slot []*room.Slot) error {
	q := `INSERT INTO slot (room_id, slot_id) VALUES ($1, $2)`
	s := toModels(slot)

	for i := range s {
		_, err := r.db.Exec(ctx, q, s[i].RoomID, s[i].ID)
		if err != nil {
			return err
		}
	}
	return nil

}
