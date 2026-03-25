package slot

import "time"

type slotDTO struct {
	Id     string    `json:"id"`
	RoomId string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type slotListResponse struct {
	Slots []slotDTO `json:"slots"`
}
