package pg

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
)

func toDomain(b *bookingDTO) (*booking.Booking, error) {
	status, err := booking.NewStatus(b.Status)
	if err != nil {
		return nil, err
	}
	return booking.NewBooking(
		b.ID,
		b.SlotID,
		b.UserId,
		status,
		b.ConferenceLink,
		b.CreatedAt,
	), nil
}

func toModel(b *booking.Booking) *bookingDTO {
	return &bookingDTO{
		ID:             b.ID(),
		SlotID:         b.SlotId(),
		UserId:         b.UserId(),
		Status:         b.Status().String(),
		ConferenceLink: b.ConferenceLink(),
		CreatedAt:      b.CreatedAt(),
	}
}
