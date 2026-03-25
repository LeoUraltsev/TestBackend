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

func createTestUser(t *testing.T, role string) (context.Context, *user.User) {
	t.Helper()
	u, err := user.CreateDummyUser(role)
	require.NoError(t, err)
	ctx := context.Background()
	ctxWithUser := contextutil.InsertInContextUser(ctx, u.ID().String(), u.Role().String())
	return ctxWithUser, u
}

func createServiceBooking() (*mocks.MockRepositoryBooking, *mocks.MockRepositorySlot, *mocks.MockTxManager, *serviceBooking) {
	repositoryBooking := &mocks.MockRepositoryBooking{}
	slotRepository := &mocks.MockRepositorySlot{}
	txManager := &mocks.MockTxManager{}
	service := NewServiceBooking(repositoryBooking, slotRepository, txManager, log)
	return repositoryBooking, slotRepository, txManager, service
}

func Test_serviceBooking_SuccessCreateBooking(t *testing.T) {
	ctx, u := createTestUser(t, "user")
	slotID := uuid.New()
	slot := room.NewSlot(slotID, uuid.New(), time.Now().Add(1*time.Hour), time.Now().Add(2*time.Hour))

	repositoryBooking, slotRepository, _, service := createServiceBooking()

	repositoryBooking.On("Save", ctx, mock.AnythingOfType("*booking.Booking")).Return(nil)
	slotRepository.On("GetSlot", ctx, slotID).Return(slot, nil)

	b, err := service.CreateBooking(ctx, slotID.String(), false)
	require.NoError(t, err)
	require.NotNil(t, b)
	require.Equal(t, slotID, b.SlotId())
	require.Equal(t, u.ID(), b.UserId())
	repositoryBooking.AssertCalled(t, "Save", ctx, mock.AnythingOfType("*booking.Booking"))
	slotRepository.AssertCalled(t, "GetSlot", ctx, slotID)
}

func Test_serviceBooking_SuccessListBookings(t *testing.T) {
	ctx, _ := createTestUser(t, "admin")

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

	repositoryBooking, _, _, service := createServiceBooking()
	repositoryBooking.On("GetList", ctx, pageSize, offset).Return(bookings, nil)

	bookingsRes, err := service.ListBookings(ctx, page, pageSize)
	require.NoError(t, err)
	require.Equal(t, len(bookings), len(bookingsRes))
	repositoryBooking.AssertCalled(t, "GetList", ctx, pageSize, offset)

}

func Test_serviceBooking_SuccessExpectedBookingUser(t *testing.T) {
	ctx, u := createTestUser(t, "user")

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

	repositoryBooking, _, _, service := createServiceBooking()

	repositoryBooking.On("GetListExpectedBooking", ctx, u.ID()).Return(bookings, nil)

	bookingsRes, err := service.ExpectedBookingUser(ctx)
	require.NoError(t, err)
	require.Equal(t, len(bookings), len(bookingsRes))
	repositoryBooking.AssertCalled(t, "GetListExpectedBooking", ctx, u.ID())
}

func Test_serviceBooking_SuccessCancelBooking(t *testing.T) {
	ctx, u := createTestUser(t, "user")
	bookingID := uuid.New()
	newBooking := booking.NewBooking(
		bookingID,
		uuid.New(),
		u.ID(),
		booking.ActiveStatus,
		"",
		time.Now().UTC(),
	)

	repositoryBooking, _, txManager, service := createServiceBooking()

	repositoryBooking.On("GetBooking", ctx, bookingID).Return(newBooking, nil)
	repositoryBooking.On("Save", ctx, newBooking).Return(nil)

	txManager.On("Execute", ctx, mock.AnythingOfType("func(context.Context) error")).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(context.Context) error)
		_ = fn(args.Get(0).(context.Context))
	}).Return(nil)
	bookingRes, err := service.CancelBooking(ctx, bookingID.String())
	require.NoError(t, err)
	require.NotNil(t, bookingRes)
	require.Equal(t, bookingRes.Status(), booking.CancelledStatus)
	repositoryBooking.AssertCalled(t, "GetBooking", ctx, bookingID)
	repositoryBooking.AssertCalled(t, "Save", ctx, newBooking)
	txManager.AssertCalled(t, "Execute", ctx, mock.AnythingOfType("func(context.Context) error"))
}
