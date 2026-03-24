package schedule

import (
	"context"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/google/uuid"
)

type RepositorySchedule interface {
	Save(ctx context.Context, schedule *room.Schedule) error
	ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error)
}

type RepositorySlots interface {
	SaveAll(ctx context.Context, slot []*room.Slot) error
}

type ServiceSchedule struct {
	repoSchedule RepositorySchedule
	repoSlots    RepositorySlots

	log *slog.Logger
}

func NewServiceSchedule(
	repoSchedule RepositorySchedule,
	repoSlots RepositorySlots,
	log *slog.Logger,
) *ServiceSchedule {
	return &ServiceSchedule{repoSchedule: repoSchedule, repoSlots: repoSlots, log: log}
}

// todo: нужно все обернуть в транзакцию
func (s *ServiceSchedule) Create(
	ctx context.Context,
	roomID string,
	dayOfWeek []int,
	start time.Time,
	end time.Time,
) (*room.Schedule, error) {
	log := s.log.With("roomID", roomID, "dayOfWeek", dayOfWeek, "start", start, "end", end)

	rID, err := uuid.Parse(roomID)
	if err != nil {
		log.Error("Failed to parse roomID", slog.String("err", err.Error()))
		return nil, err
	}

	ok, err := s.repoSchedule.ExistsByRoomID(ctx, rID)
	if err != nil {
		log.Error("Failed to check existence", slog.String("err", err.Error()))
		return nil, err
	}

	if ok {
		return nil, room.ErrRoomAlreadyExists
	}

	schedule, err := room.CreateSchedule(rID, dayOfWeek, start, end)
	if err != nil {
		log.Error("Failed to create schedule", slog.String("err", err.Error()))
		return nil, err
	}

	err = s.repoSchedule.Save(ctx, schedule)
	if err != nil {
		log.Error("Failed to save schedule", slog.String("err", err.Error()))
		return nil, err
	}

	//todo: вынести количество дней на которое нужно сгенерировать рассписание и длительность слотов
	slots := room.GenerateSlot(rID, schedule, time.Now(), 7, 30*time.Minute)
	err = s.repoSlots.SaveAll(ctx, slots)
	if err != nil {
		log.Error("Failed to save slots", slog.String("err", err.Error()))
		return nil, err
	}
	return schedule, nil
}
