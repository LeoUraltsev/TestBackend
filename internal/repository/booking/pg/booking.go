package pg

import (
	"context"
	"errors"
	"time"

	domainBooking "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
type RepositoryBooking struct {
	db db
}

func NewRepositoryBooking(db db) *RepositoryBooking {
	return &RepositoryBooking{db: db}
}

// todo: поправить имена столбцов в базе
func (r *RepositoryBooking) Save(ctx context.Context, booking *domainBooking.Booking) error {
	q := `INSERT INTO bookings (id, slotid, userid, status, conferencelink, createdat) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		ON CONFLICT (id) DO UPDATE 
		SET
			slotid = EXCLUDED.slotid,
			userid = EXCLUDED.userid,
			status = EXCLUDED.status,
			conferencelink = EXCLUDED.conferencelink
		`

	b := toModel(booking)

	_, err := r.db.Exec(ctx, q, &b.ID, &b.SlotID, &b.UserId, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		return err
	}

	return nil
}

func (r *RepositoryBooking) GetBooking(ctx context.Context, bookingID uuid.UUID) (*domainBooking.Booking, error) {
	q := "SELECT id, slotid, userid, status, conferencelink, createdat FROM bookings WHERE id = $1"
	var b bookingDTO
	err := r.db.QueryRow(ctx, q, bookingID).Scan(&b.ID, &b.SlotID, &b.UserId, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		return nil, err
	}
	res, err := toDomain(&b)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (r *RepositoryBooking) GetList(ctx context.Context, limit int, offset int) ([]*domainBooking.Booking, error) {
	q := `SELECT id, slotid, userid, status, conferencelink, createdat FROM bookings LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scan(rows)
}

// todo: проверить в тз нужно ли исключать отменненные брони
func (r *RepositoryBooking) GetListExpectedBooking(ctx context.Context, userID uuid.UUID) ([]*domainBooking.Booking, error) {
	q := `SELECT b.id, b.slotid, b.userid, b.status, b.conferencelink, b.createdat 
			FROM bookings b 
			JOIN slots s ON s.id = b.slotid
			WHERE s.start_time > $1 AND b.userid = $2 `

	rows, err := r.db.Query(ctx, q, time.Now().UTC(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainBooking.ErrBookingNotFound
		}
		return nil, err
	}
	defer rows.Close()
	return r.scan(rows)
}

func (r *RepositoryBooking) scan(rows pgx.Rows) ([]*domainBooking.Booking, error) {
	var res []*domainBooking.Booking
	for rows.Next() {
		var b bookingDTO
		err := rows.Scan(&b.ID, &b.SlotID, &b.UserId, &b.Status, &b.ConferenceLink, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		booking, err := toDomain(&b)
		if err != nil {
			return nil, err
		}
		res = append(res, booking)
	}
	return res, nil
}
