package pg

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
)

func toDomain(r *Room) (*room.Room, error) {
	name, err := room.NewName(r.Name)
	if err != nil {
		return nil, err
	}

	return room.NewRoom(r.ID, name, r.Description, r.Capacity, r.CreatedAt), nil
}

func toModel(r *room.Room) *Room {
	return &Room{
		ID:          r.ID(),
		Name:        r.Name().String(),
		Description: r.Description(),
		Capacity:    r.Capacity(),
		CreatedAt:   r.CreatedAt(),
	}
}
