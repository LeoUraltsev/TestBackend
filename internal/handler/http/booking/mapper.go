package booking

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
)

func toDTO(b *booking.Booking) bookingDTO {
	return bookingDTO{
		Id:             b.ID().String(),
		SlotId:         b.ID().String(),
		UserId:         b.UserId().String(),
		Status:         b.Status().String(),
		ConferenceLink: b.ConferenceLink(),
		CreatedAt:      b.CreatedAt(),
	}
}

func toDTOs(bookings []*booking.Booking) []bookingDTO {
	dtos := make([]bookingDTO, len(bookings))
	for i, b := range bookings {
		dtos[i] = toDTO(b)
	}
	return dtos
}
