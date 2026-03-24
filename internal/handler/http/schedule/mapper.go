package schedule

import "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"

func toDTO(schedule *room.Schedule) ScheduleDTO {
	return ScheduleDTO{
		Id:         schedule.ID().String(),
		RoomId:     schedule.RoomId().String(),
		DaysOfWeek: schedule.DaysOfWeek(),
		StartTime:  schedule.StartTime().String(),
		EndTime:    schedule.EndTime().String(),
	}
}
