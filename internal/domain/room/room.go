package room

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameIsEmpty       = errors.New("empty name")
	ErrRoomAlreadyExists = errors.New("room already exists")
	ErrAccessDenied      = errors.New("access denied")
	ErrRoomNotFound      = errors.New("room not found")
)

type Room struct {
	id          uuid.UUID
	name        Name
	description string // todo: останется время сделать валидацию. пропускаю так как поле опциональное
	capacity    int    // todo: останется время сделать валидацию. пропускаю так как поле опциональное
	createdAt   time.Time
}

func NewRoom(
	id uuid.UUID,
	name Name,
	description string,
	capacity int,
	createdAt time.Time,
) *Room {
	return &Room{
		id:          id,
		name:        name,
		description: description,
		capacity:    capacity,
		createdAt:   createdAt.UTC(),
	}
}

func CreateRoom(name string, description string, capacity int) (*Room, error) {
	n, err := NewName(name)
	if err != nil {
		return nil, err
	}

	id := uuid.New()

	return NewRoom(id, n, description, capacity, time.Now().UTC()), nil
}

type Name string

func NewName(name string) (Name, error) {
	if name == "" {
		return "", ErrNameIsEmpty
	}
	return Name(name), nil
}

func (r *Room) ID() uuid.UUID        { return r.id }
func (r *Room) Name() Name           { return r.name }
func (r *Room) Description() string  { return r.description }
func (r *Room) Capacity() int        { return r.capacity }
func (r *Room) CreatedAt() time.Time { return r.createdAt }

func (n Name) String() string { return string(n) }
