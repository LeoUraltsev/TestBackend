package room

import (
	domainRoom "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
)

func toDTO(room *domainRoom.Room) *RoomDTO {
	return &RoomDTO{
		Id:          room.ID().String(),
		Name:        room.Name().String(),
		Description: room.Description(),
		Capacity:    room.Capacity(),
		CreatedAt:   room.CreatedAt(),
	}
}

func toDTOList(rooms []*domainRoom.Room) []*RoomDTO {
	res := make([]*RoomDTO, len(rooms))
	for i, room := range rooms {
		res[i] = toDTO(room)
	}
	return res
}
