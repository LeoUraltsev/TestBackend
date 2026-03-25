package slot

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

func toDTO(slot *room.Slot) slotDTO {
	return slotDTO{
		Id:     slot.ID().String(),
		RoomId: slot.RoomId().String(),
		Start:  slot.Start(),
		End:    slot.End(),
	}
}

func toDTOs(slot []*room.Slot) []slotDTO {
	res := make([]slotDTO, len(slot))
	for i, s := range slot {
		res[i] = toDTO(s)
	}
	return res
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
