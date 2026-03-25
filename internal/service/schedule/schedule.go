package schedule

import (
	"context"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/google/uuid"
)

//mockery:generate: true
type RepositorySchedule interface {
	Save(ctx context.Context, schedule *room.Schedule) error
	ExistsByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error)
}

//mockery:generate: true
type RepositorySlots interface {
	SaveAll(ctx context.Context, slot []*room.Slot) error
}

//mockery:generate: true
type TxManager interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

type ServiceSchedule struct {
	repoSchedule RepositorySchedule
	repoSlots    RepositorySlots
	txManager    TxManager
	log          *slog.Logger
}

func NewServiceSchedule(
	repoSchedule RepositorySchedule,
	repoSlots RepositorySlots,
	txManager TxManager,
	log *slog.Logger,
) *ServiceSchedule {
	return &ServiceSchedule{repoSchedule: repoSchedule, repoSlots: repoSlots, txManager: txManager, log: log}
}

func (s *ServiceSchedule) Create(
	ctx context.Context,
	roomID string,
	dayOfWeek []int,
	start time.Time,
	end time.Time,
) (*room.Schedule, error) {
	log := s.log.With("roomID", roomID, "dayOfWeek", dayOfWeek, "start", start, "end", end)
	log.Info("starting creating schedule")
	role, ok := contextutil.UserRoleFromContext(ctx)
	if !ok {
		log.Error("user role not found in context")
		return nil, room.ErrAccessDenied
	}

	r, err := user.NewRole(role)
	if err != nil {
		log.Error("failed parsing user role")
		return nil, room.ErrAccessDenied
	}

	if r != user.RoleAdmin {
		log.Error("user role is not admin")
		return nil, room.ErrAccessDenied
	}

	rID, err := uuid.Parse(roomID)
	if err != nil {
		log.Error("Failed to parse roomID", slog.String("err", err.Error()))
		return nil, err
	}

	var schedule *room.Schedule

	err = s.txManager.Execute(ctx, func(ctx context.Context) error {
		ok, err = s.repoSchedule.ExistsByRoomID(ctx, rID)
		if err != nil {
			log.Error("Failed to check existence", slog.String("err", err.Error()))
			return err
		}

		if ok {
			log.Error("schedule exist")
			return room.ErrRoomAlreadyExists
		}

		schedule, err = room.CreateSchedule(rID, dayOfWeek, start, end)
		if err != nil {
			log.Error("Failed to create schedule", slog.String("err", err.Error()))
			return err
		}

		err = s.repoSchedule.Save(ctx, schedule)
		if err != nil {
			log.Error("Failed to save schedule", slog.String("err", err.Error()))
			return err
		}

		//todo: вынести количество дней на которое нужно сгенерировать рассписание и длительность слотов
		slots := room.GenerateSlot(rID, schedule, time.Now(), 7, 30*time.Minute)
		err = s.repoSlots.SaveAll(ctx, slots)
		if err != nil {
			log.Error("Failed to save slots", slog.String("err", err.Error()))
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return schedule, nil
}
