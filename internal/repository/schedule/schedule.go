package schedule

import (
	"context"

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
	return &Repository{
		db: db,
	}
}

func (r Repository) Save(ctx context.Context, schedule *room.Schedule) error {
	querySchedule := `INSERT INTO schedules (id, room_id, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5)`
	queryScheduleDays := `INSERT INTO scheduled_days (schedules_id, days_of_week) VALUES ($1,$2)`

	model := toModel(schedule)

	_, err := r.db.Exec(ctx, querySchedule, model.ID, model.RoomID, model.StartTime, model.EndTime, model.CreatedAt)
	if err != nil {
		return err
	}

	for _, v := range model.DaysOfWeek {
		_, err = r.db.Exec(ctx, queryScheduleDays, model.ID, v)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r Repository) ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error) {
	q := `SELECT COUNT(*) FROM schedules WHERE room_id = $1`
	row := r.db.QueryRow(ctx, q, roomID)
	var count int
	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}
