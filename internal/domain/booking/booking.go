package booking

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrBookingNotFound      = errors.New("booking not found")
	ErrSlotAlreadyBooked    = errors.New("slot already booked")
	ErrSlotInPast           = errors.New("cannot book past slot")
	ErrCannotCancelBooking  = errors.New("cannot cancel booking")
	ErrBookingAccessDenied  = errors.New("access denied to booking")
	ErrInvalidBookingStatus = errors.New("invalid booking status")
	ErrSlotNotFound         = errors.New("slot not found")
)

type Status string

var (
	ActiveStatus    Status = "active"
	CancelledStatus Status = "cancelled"
)

type Booking struct {
	id             uuid.UUID
	slotId         uuid.UUID
	userId         uuid.UUID
	status         Status
	conferenceLink string
	createdAt      time.Time
}

func NewBooking(
	id uuid.UUID,
	slotId uuid.UUID,
	userId uuid.UUID,
	status Status,
	conferenceLink string,
	createdAt time.Time,
) *Booking {

	createdAt = createdAt.UTC()

	return &Booking{
		id:             id,
		slotId:         slotId,
		userId:         userId,
		status:         status,
		conferenceLink: conferenceLink,
		createdAt:      createdAt,
	}
}

func CreateBooking(
	slotId uuid.UUID,
	userId uuid.UUID,
	status Status,
	conferenceLink string,
) (*Booking, error) {
	id := uuid.New()

	return NewBooking(id, slotId, userId, status, conferenceLink, time.Now()), nil
}

func NewStatus(s string) (Status, error) {
	status := Status(s)
	switch status {
	case ActiveStatus, CancelledStatus:
		return status, nil
	default:
		return "", ErrInvalidBookingStatus
	}
}

func (b *Booking) ID() uuid.UUID {
	return b.id
}
func (b *Booking) SlotId() uuid.UUID {
	return b.slotId
}
func (b *Booking) UserId() uuid.UUID {
	return b.userId
}
func (b *Booking) Status() Status {
	return b.status
}
func (b *Booking) ConferenceLink() string {
	return b.conferenceLink
}
func (b *Booking) CreatedAt() time.Time {
	return b.createdAt
}

func (b *Booking) ChangeStatus(status Status) {
	b.status = status
}

func (s Status) String() string {
	return string(s)
}
