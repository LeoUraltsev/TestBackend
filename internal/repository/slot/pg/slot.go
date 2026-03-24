package pg

import (
	"context"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/google/uuid"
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

func (r Repository) GetSlot(ctx context.Context, slotID uuid.UUID) (*room.Slot, error) {
	q := `SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`
	var s slot
	if err := r.db.QueryRow(ctx, q, slotID).Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			//todo: перенести ошибку к слоту
			return nil, booking.ErrSlotNotFound
		}
		return nil, err
	}

	return toDomain(s), nil

}
