package booking

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/booking/mocks"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var log = slog.New(slog.NewJSONHandler(io.Discard, nil))

func Test_serviceBooking_SuccessCreateBooking(t *testing.T) {
	ctx := context.Background()
	slotID := uuid.New()
	roomID := uuid.New()
	slot := room.NewSlot(slotID, roomID, time.Now().Add(1*time.Hour), time.Now().Add(2*time.Hour))
	u, err := user.CreateDummyUser("user")
	require.NoError(t, err)

	ctxWithUser := contextutil.InsertInContextUser(ctx, u.ID().String(), u.Role().String())

	repositoryBooking := &mocks.MockRepositoryBooking{}
	repositoryBooking.On("Save", ctxWithUser, mock.AnythingOfType("*booking.Booking")).Return(nil)
	slotRepository := &mocks.MockRepositorySlot{}
	slotRepository.On("GetSlot", ctxWithUser, slotID).Return(slot, nil)
	tx := &mocks.MockTxManager{}

	service := NewServiceBooking(repositoryBooking, slotRepository, tx, log)

	booking, err := service.CreateBooking(ctxWithUser, slotID.String(), false)
	require.NoError(t, err)
	require.NotNil(t, booking)
	require.Equal(t, slotID, booking.SlotId())
	require.Equal(t, u.ID(), booking.UserId())

	repositoryBooking.AssertCalled(t, "Save", ctxWithUser, mock.AnythingOfType("*booking.Booking"))
	slotRepository.AssertCalled(t, "GetSlot", ctxWithUser, slotID)
}

func Test_serviceBooking_SuccessListBookings(t *testing.T) {
	ctx := context.Background()

	u, err := user.CreateDummyUser("admin")
	require.NoError(t, err)

	page := 1
	pageSize := 10

	offset := (page - 1) * pageSize

	bookings := make([]*booking.Booking, pageSize)
	for i := range bookings {
		slotID := uuid.New()
		userID := uuid.New()
		status := booking.ActiveStatus
		link := ""
		b, err := booking.CreateBooking(slotID, userID, status, link)
		require.NoError(t, err)
		require.NotNil(t, b)
		bookings[i] = b
	}

	ctxWithUser := contextutil.InsertInContextUser(ctx, u.ID().String(), u.Role().String())
	repositoryBooking := &mocks.MockRepositoryBooking{}
	repositoryBooking.On("GetList", ctxWithUser, pageSize, offset).Return(bookings, nil)
	slotRepository := &mocks.MockRepositorySlot{}
	txManager := &mocks.MockTxManager{}
	service := NewServiceBooking(repositoryBooking, slotRepository, txManager, log)
	bookingsRes, err := service.ListBookings(ctxWithUser, page, pageSize)
	require.NoError(t, err)
	require.Equal(t, len(bookings), len(bookingsRes))
	repositoryBooking.AssertCalled(t, "GetList", ctxWithUser, pageSize, offset)

}

func Test_serviceBooking_SuccessExpectedBookingUser(t *testing.T) {
	ctx := context.Background()

	u, err := user.CreateDummyUser("user")
	require.NoError(t, err)
	ctxWithUser := contextutil.InsertInContextUser(ctx, u.ID().String(), u.Role().String())

	bookings := make([]*booking.Booking, 10)
	for i := range bookings {
		slotID := uuid.New()
		status := booking.ActiveStatus
		link := ""
		b, err := booking.CreateBooking(slotID, u.ID(), status, link)
		require.NoError(t, err)
		require.NotNil(t, b)
		bookings[i] = b
	}

	repositoryBooking := &mocks.MockRepositoryBooking{}
	repositoryBooking.On("GetListExpectedBooking", ctxWithUser, u.ID()).Return(bookings, nil)
	slotRepository := &mocks.MockRepositorySlot{}
	txManager := &mocks.MockTxManager{}
	service := NewServiceBooking(repositoryBooking, slotRepository, txManager, log)

	bookingsRes, err := service.ExpectedBookingUser(ctxWithUser)
	require.NoError(t, err)
	require.Equal(t, len(bookings), len(bookingsRes))
	repositoryBooking.AssertCalled(t, "GetListExpectedBooking", ctxWithUser, u.ID())
}

func Test_serviceBooking_SuccessCancelBooking(t *testing.T) {
	ctx := context.Background()
	u, err := user.CreateDummyUser("user")
	require.NoError(t, err)
	bookingID := uuid.New()
	newBooking := booking.NewBooking(
		bookingID,
		uuid.New(),
		u.ID(),
		booking.ActiveStatus,
		"",
		time.Now().UTC(),
	)

	ctxWithUser := contextutil.InsertInContextUser(ctx, u.ID().String(), u.Role().String())
	repositoryBooking := &mocks.MockRepositoryBooking{}
	repositoryBooking.On("GetBooking", ctxWithUser, bookingID).Return(newBooking, nil)
	repositoryBooking.On("Save", ctxWithUser, newBooking).Return(nil)

	slotRepository := &mocks.MockRepositorySlot{}
	txManager := &mocks.MockTxManager{}
	txManager.On("Execute", ctxWithUser, mock.AnythingOfType("func(context.Context) error")).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(context.Context) error)
		_ = fn(args.Get(0).(context.Context))
	}).Return(nil)
	service := NewServiceBooking(repositoryBooking, slotRepository, txManager, log)
	bookingRes, err := service.CancelBooking(ctxWithUser, bookingID.String())
	require.NoError(t, err)
	require.NotNil(t, bookingRes)
	require.Equal(t, bookingRes.Status(), booking.CancelledStatus)
	repositoryBooking.AssertCalled(t, "GetBooking", ctxWithUser, bookingID)
	repositoryBooking.AssertCalled(t, "Save", ctxWithUser, newBooking)
	txManager.AssertCalled(t, "Execute", ctxWithUser, mock.AnythingOfType("func(context.Context) error"))
}
