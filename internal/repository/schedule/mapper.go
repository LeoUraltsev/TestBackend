package schedule

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
)

func toDomain(schedule schedule) *room.Schedule {
	return room.NewSchedule(schedule.ID, schedule.RoomID, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime, schedule.CreatedAt)
}

func toModel(s *room.Schedule) schedule {
	return schedule{
		ID:         s.ID(),
		RoomID:     s.ID(),
		DaysOfWeek: s.DaysOfWeek(),
		StartTime:  s.StartTime(),
		EndTime:    s.EndTime(),
		CreatedAt:  s.CreatedAt(),
	}
}
