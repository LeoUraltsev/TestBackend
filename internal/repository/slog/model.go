package slog

import "github.com/google/uuid"

type slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
}
