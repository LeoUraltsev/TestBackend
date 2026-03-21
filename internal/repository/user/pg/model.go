package pg

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	id        uuid.UUID
	email     string
	role      string
	createdAt time.Time
}
