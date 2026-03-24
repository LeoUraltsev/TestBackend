package booking

import (
	"context"
	"log/slog"
	"time"

	domainBooking "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/google/uuid"
)

var hardConferenceLink = "Link to conference"

type RepositoryBooking interface {
	Save(ctx context.Context, booking *domainBooking.Booking) error
	GetBooking(ctx context.Context, bookingID uuid.UUID) (*domainBooking.Booking, error)
	GetList(ctx context.Context, limit int, offset int) ([]*domainBooking.Booking, error)
	GetListExpectedBooking(ctx context.Context, userID uuid.UUID) ([]*domainBooking.Booking, error)
}

type RepositorySlot interface {
	GetSlot(ctx context.Context, slotID uuid.UUID) (*room.Slot, error)
}

type serviceBooking struct {
	repositoryBooking RepositoryBooking
	repositorySlot    RepositorySlot
	log               *slog.Logger
}

func NewServiceBooking(repositoryBooking RepositoryBooking, slot RepositorySlot, log *slog.Logger) *serviceBooking {
	return &serviceBooking{
		repositoryBooking: repositoryBooking,
		repositorySlot:    slot,
		log:               log,
	}
}

// todo: вынести проверки роли в отельный метод
func (s *serviceBooking) CreateBooking(
	ctx context.Context,
	slotID string,
	createConferenceLink bool,
) (*domainBooking.Booking, error) {

	uID, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	userID, err := uuid.Parse(uID)
	if err != nil {
		return nil, err
	}

	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	ok, err = user.RoleUser.HasRole(role)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	sID, err := uuid.Parse(slotID)
	if err != nil {
		return nil, err
	}

	conferenceLink := ""
	if createConferenceLink {
		conferenceLink = hardConferenceLink
	}

	slot, err := s.repositorySlot.GetSlot(ctx, sID)
	if err != nil {
		return nil, err
	}

	if !slot.Start().Before(time.Now().UTC()) {
		return nil, domainBooking.ErrSlotInPast
	}

	b, err := domainBooking.CreateBooking(sID, userID, domainBooking.ActiveStatus, conferenceLink)
	if err != nil {
		return nil, err
	}

	err = s.repositoryBooking.Save(ctx, b)
	if err != nil {
		return nil, err
	}

	return b, nil

}

func (s *serviceBooking) ListBookings(ctx context.Context, page int, pageSize int) ([]*domainBooking.Booking, error) {
	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}
	ok, err := user.RoleAdmin.HasRole(role)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	offset := (page - 1) * pageSize
	bookings, err := s.repositoryBooking.GetList(ctx, pageSize, offset)
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

func (s *serviceBooking) ExpectedBookingUser(ctx context.Context) ([]*domainBooking.Booking, error) {
	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}
	ok, err := user.RoleUser.HasRole(role)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	id, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}
	uID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	expectedBooking, err := s.repositoryBooking.GetListExpectedBooking(ctx, uID)
	if err != nil {
		return nil, err
	}

	return expectedBooking, nil

}

// todo: в транзакцию
func (s *serviceBooking) CancelBooking(ctx context.Context, bookingID string) (*domainBooking.Booking, error) {
	id, err := uuid.Parse(bookingID)
	if err != nil {
		return nil, err
	}

	userID, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}
	uID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	ok, err = user.RoleAdmin.HasRole(role)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	booking, err := s.repositoryBooking.GetBooking(ctx, id)
	if err != nil {
		return nil, err
	}

	if booking.UserId() != uID {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	if booking.Status() == domainBooking.CancelledStatus {
		return booking, nil
	}

	booking.ChangeStatus(domainBooking.CancelledStatus)

	err = s.repositoryBooking.Save(ctx, booking)
	if err != nil {
		return nil, err
	}
	return booking, nil
}
