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

func createServiceSchedule() (*mocks.MockRepositorySchedule, *mocks.MockRepositorySlots, *ServiceSchedule) {
	schedule := &mocks.MockRepositorySchedule{}
	slot := &mocks.MockRepositorySlots{}
	service := NewServiceSchedule(schedule, slot, log)
	return schedule, slot, service
}

func TestServiceSchedule_SuccessCreate(t *testing.T) {
	ctx, _ := createTestUser(t, "admin")
	roomID := uuid.New()
	daysOfWeek := []int{1, 2, 3, 4}
	start := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 22, 0, 0, 0, time.UTC)

	schedule, slots, serviceSchedule := createServiceSchedule()
	schedule.On("Save", ctx, mock.AnythingOfType("*room.Schedule")).Return(nil)
	schedule.On("ExistsByRoomID", ctx, roomID).Return(false, nil)
	slots.On("SaveAll", ctx, mock.AnythingOfType("[]*room.Slot")).Return(nil)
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
