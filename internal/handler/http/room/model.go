package room

import "time"

type RoomDTO struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
}

type listRoomsResponse struct {
	Rooms []*RoomDTO `json:"rooms"`
}

type createRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
}

type createRoomResponse struct {
	Room *RoomDTO `json:"room"`
}
