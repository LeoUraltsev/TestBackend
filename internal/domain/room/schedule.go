package room

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmptyDaysOfWeek    = errors.New("days of week cannot be empty")
	ErrEndTimeBeforeStart = errors.New("end time before start")
	ErrInvalidDayOfWeek   = errors.New("invalid day of week")
	ErrDuplicateDay       = errors.New("duplicate day of week")
	ErrScheduleExists     = errors.New("schedule already exists")
)

type Schedule struct {
	id         uuid.UUID
	roomId     uuid.UUID
	daysOfWeek []int
	startTime  time.Time
	endTime    time.Time
	createdAt  time.Time
}

func NewSchedule(
	id uuid.UUID,
	roomId uuid.UUID,
	daysOfWeek []int,
	startTime time.Time,
	endTime time.Time,
	createdAt time.Time,
) *Schedule {
	startTime = startTime.UTC()
	endTime = endTime.UTC()
	createdAt = createdAt.UTC()
	return &Schedule{id: id, roomId: roomId, daysOfWeek: daysOfWeek, startTime: startTime, endTime: endTime, createdAt: createdAt}
}

func CreateSchedule(
	roomId uuid.UUID,
	daysOfWeek []int,
	startTime time.Time,
	endTime time.Time,
) (*Schedule, error) {
	id := uuid.New()

	if len(daysOfWeek) == 0 {
		return nil, ErrEmptyDaysOfWeek
	}

	startTime = time.Date(2026, 1, 1, startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	endTime = time.Date(2026, 1, 1, endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

	if !startTime.Before(endTime) {
		return nil, ErrEndTimeBeforeStart
	}

	m := make(map[int]struct{})
	for _, day := range daysOfWeek {
		if day < 1 || day > 7 {
			return nil, ErrInvalidDayOfWeek
		}
		if _, ok := m[day]; ok {
			return nil, ErrDuplicateDay
		}
		m[day] = struct{}{}
	}
	createdAt := time.Now().UTC()

	return NewSchedule(id, roomId, daysOfWeek, startTime, endTime, createdAt), nil
}

func (s *Schedule) ID() uuid.UUID {
	return s.id
}

func (s *Schedule) RoomId() uuid.UUID {
	return s.roomId
}

func (s *Schedule) DaysOfWeek() []int {
	return s.daysOfWeek
}

func (s *Schedule) StartTime() time.Time {
	return s.startTime
}

func (s *Schedule) EndTime() time.Time {
	return s.endTime
}

func (s *Schedule) CreatedAt() time.Time {
	return s.createdAt
}
