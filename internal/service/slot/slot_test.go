package slot

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/slot/mocks"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/google/uuid"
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

func createSlotService() (*mocks.MockRepositorySlot, *ServiceSlot) {
	repo := &mocks.MockRepositorySlot{}
	slot := NewServiceSlot(repo, log)
	return repo, slot
}

func TestServiceSlot_SuccessAvailableSlots(t *testing.T) {
	ctx, _ := createTestUser(t, "admin")
	roomID := uuid.New()

	slots := make([]*room.Slot, 5)
	for i := range slots {
		slots[i] = room.NewSlot(
			uuid.New(),
			roomID,
			time.Date(2026, 5, 1, 10, 30*i, 0, 0, time.UTC),
			time.Date(2026, 5, 1, 10, 30*i+1, 0, 0, time.UTC),
		)

	}

	date := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	repositorySlot, service := createSlotService()
	repositorySlot.On("GetAvailableSlots", ctx, roomID, date).Return(slots, nil)

	_, err := service.AvailableSlots(ctx, roomID.String(), date)
	require.NoError(t, err)

}
