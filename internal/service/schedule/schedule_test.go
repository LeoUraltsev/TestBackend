package schedule

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/schedule/mocks"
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

func createServiceSchedule() (*mocks.MockRepositorySchedule, *mocks.MockRepositorySlots, *mocks.MockTxManager, *ServiceSchedule) {
	schedule := &mocks.MockRepositorySchedule{}
	slot := &mocks.MockRepositorySlots{}
	txManager := &mocks.MockTxManager{}
	service := NewServiceSchedule(schedule, slot, txManager, log)
	return schedule, slot, txManager, service
}

func TestServiceSchedule_SuccessCreate(t *testing.T) {
	ctx, _ := createTestUser(t, "admin")
	roomID := uuid.New()
	daysOfWeek := []int{1, 2, 3, 4}
	start := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 22, 0, 0, 0, time.UTC)

	schedule, slots, txManager, serviceSchedule := createServiceSchedule()
	schedule.On("Save", ctx, mock.AnythingOfType("*room.Schedule")).Return(nil)
	schedule.On("ExistsByRoomID", ctx, roomID).Return(false, nil)
	slots.On("SaveAll", ctx, mock.AnythingOfType("[]*room.Slot")).Return(nil)
	txManager.On("Execute", ctx, mock.AnythingOfType("func(context.Context) error")).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(context.Context) error)
		_ = fn(args.Get(0).(context.Context))
	}).Return(nil)
	scheduleRes, err := serviceSchedule.Create(ctx, roomID.String(), daysOfWeek, start, end)
	require.NoError(t, err)
	require.NotNil(t, scheduleRes)
	require.Equal(t, daysOfWeek, scheduleRes.DaysOfWeek())
	require.Equal(t, roomID, scheduleRes.RoomId())
	require.Equal(t, start.Hour(), scheduleRes.StartTime().Hour())
	require.Equal(t, start.Minute(), scheduleRes.StartTime().Minute())
	require.Equal(t, end.Hour(), scheduleRes.EndTime().Hour())
	require.Equal(t, end.Minute(), scheduleRes.EndTime().Minute())

}
