package booking

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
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

func mapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, booking.ErrBookingAccessDenied):
		httputil.RenderError(w, http.StatusForbidden, httputil.ErrInvalidRequest)
		break
	case errors.Is(err, booking.ErrSlotInPast):
		httputil.RenderError(w, http.StatusForbidden, httputil.ErrInvalidRequest)
		break
	case errors.Is(err, booking.ErrSlotNotFound):
		httputil.RenderError(w, http.StatusNotFound, httputil.ErrInvalidRequest)
		break
	case errors.Is(err, booking.ErrSlotAlreadyBooked):
		httputil.RenderError(w, http.StatusConflict, httputil.ErrSlotAlreadyBooked)
		break
	case errors.Is(err, booking.ErrBookingNotFound):
		httputil.RenderError(w, http.StatusNotFound, httputil.ErrInvalidRequest)
	default:
		httputil.RenderError(w, http.StatusInternalServerError, httputil.ErrInternalServer)
	}
}
