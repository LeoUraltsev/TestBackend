package slot

import (
	"context"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/google/uuid"
)

type RepositorySlot interface {
	GetSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*room.Slot, error)
}

type ServiceSlot struct {
	repo RepositorySlot

	log *slog.Logger
}

func NewServiceSlot(repo RepositorySlot, log *slog.Logger) *ServiceSlot {
	return &ServiceSlot{
		repo: repo,
		log:  log,
	}
}

func (s *ServiceSlot) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*room.Slot, error) {
	return nil, nil
}
