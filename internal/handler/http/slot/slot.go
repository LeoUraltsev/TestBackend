package slot

import (
	"context"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/middleware"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

type ServiceSlot interface {
	AvailableSlots(ctx context.Context, roomID string, date time.Time) ([]*room.Slot, error)
}

type Handler struct {
	mux         *http.ServeMux
	jwtManager  *jwt.Token
	serviceSlot ServiceSlot
}

func NewHandler(mux *http.ServeMux, jwtManager *jwt.Token, serviceSlot ServiceSlot) *Handler {

	return &Handler{
		mux:         mux,
		jwtManager:  jwtManager,
		serviceSlot: serviceSlot,
	}
}

func (h *Handler) RegisterRoutes() {
	mw := middleware.NewAuthMiddleware(h.jwtManager)
	h.mux.Handle("/rooms/{roomId}/slots/list", mw.Auth(h.slots))
}

func (h *Handler) slots(w http.ResponseWriter, r *http.Request) {
	rID := r.PathValue("roomId")
	if rID == "" {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	q := r.URL.Query()
	dateString, ok := q["date"]
	if !ok {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}
	if dateString[0] == "" {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}
	date, err := time.Parse("2006-01-02", dateString[0])
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	slots, err := h.serviceSlot.AvailableSlots(r.Context(), rID, date)
	if err != nil {
		mapError(w, err)
		return
	}

	resp := toDTOs(slots)
	httputil.RenderJSON(w, http.StatusOK, slotListResponse{resp})

}
