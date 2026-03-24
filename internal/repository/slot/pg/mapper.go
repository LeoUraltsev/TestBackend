package pg

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
)

func toModel(s *room.Slot) slot {
	return slot{
		ID:     s.ID(),
		RoomID: s.RoomId(),
		Start:  s.Start(),
		End:    s.End(),
	}
}

func toModels(s []*room.Slot) []slot {
	res := make([]slot, len(s))
	for i, v := range s {
		res[i] = toModel(v)
	}
	return res
}

func toDomain(s slot) *room.Slot {
	return room.NewSlot(s.ID, s.RoomID, s.Start, s.End)
}
