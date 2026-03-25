package pg

import (
	"time"

	"github.com/google/uuid"
)

type slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Start  time.Time
	End    time.Time
}
