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

//mockery:generate: true
type RepositoryBooking interface {
	Save(ctx context.Context, booking *domainBooking.Booking) error
	GetBooking(ctx context.Context, bookingID uuid.UUID) (*domainBooking.Booking, error)
	GetList(ctx context.Context, limit int, offset int) ([]*domainBooking.Booking, error)
	GetListExpectedBooking(ctx context.Context, userID uuid.UUID) ([]*domainBooking.Booking, error)
}

//mockery:generate: true
type RepositorySlot interface {
	GetSlot(ctx context.Context, slotID uuid.UUID) (*room.Slot, error)
}

//mockery:generate: true
type TxManager interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type serviceBooking struct {
	repositoryBooking RepositoryBooking
	repositorySlot    RepositorySlot
	txManager         TxManager
	log               *slog.Logger
}

func NewServiceBooking(
	repositoryBooking RepositoryBooking,
	slot RepositorySlot,
	txManager TxManager,
	log *slog.Logger,
) *serviceBooking {
	return &serviceBooking{
		repositoryBooking: repositoryBooking,
		repositorySlot:    slot,
		log:               log,
		txManager:         txManager,
	}
}

// todo: вынести проверки роли в отельный метод
func (s *serviceBooking) CreateBooking(
	ctx context.Context,
	slotID string,
	createConferenceLink bool,
) (*domainBooking.Booking, error) {

	log := s.log.With(slog.String("slotID", slotID))
	log.Info("creating booking")

	uID, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		log.Error("could not get userID from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	userID, err := uuid.Parse(uID)
	if err != nil {
		log.Error("could not parse userID to UUID", slog.String("err", err.Error()))
		return nil, err
	}

	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		log.Error("could not get role from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	ok, err = user.RoleUser.HasRole(role)
	if err != nil {
		log.Error("could not check role user", slog.String("err", err.Error()))
		return nil, domainBooking.ErrBookingAccessDenied
	}
	if !ok {
		return nil, domainBooking.ErrBookingAccessDenied
	}

	sID, err := uuid.Parse(slotID)
	if err != nil {
		log.Error("could not parse slot ID", slog.String("err", err.Error()))
		return nil, err
	}

	conferenceLink := ""
	if createConferenceLink {
		conferenceLink = hardConferenceLink
	}

	slot, err := s.repositorySlot.GetSlot(ctx, sID)
	if err != nil {
		log.Error("could not get slot", slog.String("err", err.Error()))
		return nil, domainBooking.ErrSlotNotFound
	}
	now := time.Now().UTC()
	if !slot.Start().After(now) {
		log.Error("slot in past", slog.Time("start", slot.Start()), slog.Time("now", now))
		return nil, domainBooking.ErrSlotInPast
	}

	b, err := domainBooking.CreateBooking(sID, userID, domainBooking.ActiveStatus, conferenceLink)
	if err != nil {
		log.Error("could not create booking", slog.String("err", err.Error()))
		return nil, err
	}

	err = s.repositoryBooking.Save(ctx, b)
	if err != nil {
		log.Error("could not save booking", slog.String("err", err.Error()))
		return nil, err
	}

	log.Info("booking created", slog.String("slotID", slotID), slog.String("bookingID", b.ID().String()))
	return b, nil

}

func (s *serviceBooking) ListBookings(ctx context.Context, page int, pageSize int) ([]*domainBooking.Booking, error) {
	log := s.log
	log.Info("getting bookings", slog.Int("page", page), slog.Int("pageSize", pageSize))
	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		log.Error("could not get role from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}
	ok, err := user.RoleAdmin.HasRole(role)
	if err != nil {
		log.Error("could not check role user", slog.String("err", err.Error()))
		return nil, err
	}
	if !ok {
		log.Error("user not admin")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	offset := (page - 1) * pageSize
	bookings, err := s.repositoryBooking.GetList(ctx, pageSize, offset)
	if err != nil {
		log.Error("could not get bookings", slog.String("err", err.Error()))
		return nil, err
	}
	log.Info("success getting bookings", slog.Int("total", len(bookings)))
	return bookings, nil
}

func (s *serviceBooking) ExpectedBookingUser(ctx context.Context) ([]*domainBooking.Booking, error) {
	log := s.log
	log.Info("getting bookings")
	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		log.Error("could not get role from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}
	ok, err := user.RoleUser.HasRole(role)
	if err != nil {
		log.Error("could not check role user", slog.String("err", err.Error()))
		return nil, err
	}
	if !ok {
		log.Error("user not role user")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	id, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		log.Error("could not get userID from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}
	uID, err := uuid.Parse(id)
	if err != nil {
		log.Error("could not parse user ID to UUID", slog.String("err", err.Error()))
		return nil, err
	}

	expectedBooking, err := s.repositoryBooking.GetListExpectedBooking(ctx, uID)
	if err != nil {
		log.Error("could not get expected booking", slog.String("err", err.Error()))
		return nil, err
	}

	log.Info("success getting expected bookings", slog.Int("total", len(expectedBooking)))
	return expectedBooking, nil
}

func (s *serviceBooking) CancelBooking(ctx context.Context, bookingID string) (*domainBooking.Booking, error) {
	log := s.log.With(slog.String("bookingID", bookingID))
	log.Info("cancelling booking")
	id, err := uuid.Parse(bookingID)
	if err != nil {
		log.Error("could not parse booking ID to UUID", slog.String("err", err.Error()))
		return nil, err
	}

	userID, ok := contextutil.UserIDFromContext(ctx)
	if !ok {
		log.Error("could not get userID from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}
	uID, err := uuid.Parse(userID)
	if err != nil {
		log.Error("could not parse user ID to UUID", slog.String("err", err.Error()))
		return nil, err
	}

	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		log.Error("could not get role from context")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	ok, err = user.RoleUser.HasRole(role)
	if err != nil {
		log.Error("could not check role user", slog.String("err", err.Error()))
		return nil, err
	}
	if !ok {
		log.Error("user not role user")
		return nil, domainBooking.ErrBookingAccessDenied
	}

	var booking *domainBooking.Booking
	err = s.txManager.Execute(ctx, func(ctx context.Context) error {
		booking, err = s.repositoryBooking.GetBooking(ctx, id)
		if err != nil {
			log.Error("could not get booking", slog.String("err", err.Error()))
			return err
		}

		if booking.UserId() != uID {
			log.Error("user no owner booking")
			return domainBooking.ErrBookingAccessDenied
		}

		if booking.Status() == domainBooking.CancelledStatus {
			log.Info("booking already cancelled")
			return nil
		}

		booking.ChangeStatus(domainBooking.CancelledStatus)

		err = s.repositoryBooking.Save(ctx, booking)
		if err != nil {
			log.Error("could not save booking", slog.String("err", err.Error()))
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	log.Info("success cancelling booking")
	return booking, nil
}
