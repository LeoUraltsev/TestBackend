package schedule

import (
	"time"

	"github.com/google/uuid"
)

type schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int
	StartTime  time.Time
	EndTime    time.Time
	CreatedAt  time.Time
}
