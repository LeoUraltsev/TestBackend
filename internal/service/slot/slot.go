package slot

import (
	"context"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/google/uuid"
)

//mockery:generate: true
type RepositorySlot interface {
	GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*room.Slot, error)
}

type ServiceSlot struct {
	repoSlot RepositorySlot

	log *slog.Logger
}

func NewServiceSlot(repo RepositorySlot, log *slog.Logger) *ServiceSlot {
	return &ServiceSlot{
		repoSlot: repo,
		log:      log,
	}
}

func (s *ServiceSlot) AvailableSlots(ctx context.Context, roomID string, date time.Time) ([]*room.Slot, error) {
	log := s.log.With(slog.String("room_id", roomID), slog.String("date", date.UTC().String()))

	log.Info("getting available slots")

	rID, err := uuid.Parse(roomID)
	if err != nil {
		log.Error("failed parsing room id")
		return nil, err
	}
	date = date.UTC()

	slots, err := s.repoSlot.GetAvailableSlots(ctx, rID, date)
	if err != nil {
		return nil, err
	}

	return slots, nil
}
