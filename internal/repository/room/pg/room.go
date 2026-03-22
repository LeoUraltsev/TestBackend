package pg

import (
	"context"
	"errors"
	"fmt"

	rm "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
type RoomRepository struct {
	db db
}

func NewRoomRepository(db db) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r RoomRepository) Save(ctx context.Context, room *rm.Room) error {
	modelRoom := toModel(room)
	q := `INSERT INTO rooms (id, name, description, capacity, created_at) 
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.Exec(
		ctx,
		q,
		modelRoom.ID,
		modelRoom.Name,
		modelRoom.Description,
		modelRoom.Capacity,
		modelRoom.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return rm.ErrRoomAlreadyExists
		}
		return fmt.Errorf("could not create room: %w", err)
	}

	return nil
}

func (r RoomRepository) AllRooms(ctx context.Context) ([]*rm.Room, error) {
	q := `SELECT id, name, description, capacity, created_at FROM rooms`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("failed collect all rooms: %w", err)
	}
	defer rows.Close()
	domainRooms := make([]*rm.Room, 0)
	for rows.Next() {
		var modelRoom Room
		if err = rows.Scan(
			&modelRoom.ID,
			&modelRoom.Name,
			&modelRoom.Description,
			&modelRoom.Capacity,
			&modelRoom.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed scan room: %w", err)
		}
		domainRoom, err := toDomain(&modelRoom)
		if err != nil {
			return nil, fmt.Errorf("failed collect room: %w", err)
		}
		domainRooms = append(domainRooms, domainRoom)
	}

	return domainRooms, nil
}
