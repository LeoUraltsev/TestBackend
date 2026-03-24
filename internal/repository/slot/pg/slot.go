package pg

import (
	"context"
	"time"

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
	q := `INSERT INTO slots (id, room_id, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5)`
	s := toModels(slot)

	for _, v := range s {
		_, err := r.db.Exec(ctx, q, v.ID, v.RoomID, v.Start, v.End, time.Now().UTC())
		if err != nil {
			return err
		}
	}
	return nil

}
