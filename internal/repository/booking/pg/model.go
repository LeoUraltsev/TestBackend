package pg

import (
	"time"

	"github.com/google/uuid"
)

type bookingDTO struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserId         uuid.UUID
	Status         string
	ConferenceLink string
	CreatedAt      time.Time
}
