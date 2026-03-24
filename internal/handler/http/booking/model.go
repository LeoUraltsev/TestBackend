package booking

import "time"

type bookingDTO struct {
	Id             string    `json:"id"`
	SlotId         string    `json:"slotId"`
	UserId         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

type paginationDTO struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type bookingCreateRequest struct {
	SlotId               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}
type bookingCreateResponse struct {
	Booking bookingDTO `json:"booking"`
}

type bookingListResponse struct {
	Bookings   []bookingDTO  `json:"bookings"`
	Pagination paginationDTO `json:"pagination"`
}

type bookingMyResponse struct {
	Booking []bookingDTO `json:"booking"`
}

type bookingCancelResponse struct {
	Booking bookingDTO `json:"booking"`
}
