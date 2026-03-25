package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/middleware"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

type ServiceSchedule interface {
	Create(
		ctx context.Context,
		roomID string,
		dayOfWeek []int,
		start time.Time,
		end time.Time,
	) (*room.Schedule, error)
}

type Handler struct {
	mux        *http.ServeMux
	jwtManager *jwt.Token
	service    ServiceSchedule
}

func NewHandler(mux *http.ServeMux, jwtManager *jwt.Token, service ServiceSchedule) *Handler {
	return &Handler{
		mux:        mux,
		jwtManager: jwtManager,
		service:    service,
	}
}

func (h *Handler) RegisterRoutes() {
	mw := middleware.NewAuthMiddleware(h.jwtManager)
	h.mux.Handle("POST /rooms/{roomId}/schedule/create", mw.Auth(h.create))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	/*
		1. Получить room id из пути
		2. Получить тело из body
		3. Передать в сервис
		4. Вернуть ответ
	*/

	roomID := r.PathValue("roomId")
	if roomID == "" {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	st, err := time.Parse("15:04", req.StartTime)
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	et, err := time.Parse("15:04", req.EndTime)
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	create, err := h.service.Create(r.Context(), roomID, req.DaysOfWeek, st, et)
	if err != nil {
		if errors.Is(err, room.ErrEmptyDaysOfWeek) || errors.Is(err, room.ErrInvalidDayOfWeek) || errors.Is(err, room.ErrDuplicateDay) {
			httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
			return
		}
		if errors.Is(err, room.ErrAccessDenied) {
			httputil.RenderError(w, http.StatusForbidden, httputil.ErrInvalidRequest)
			return
		}
		if errors.Is(err, room.ErrRoomNotFound) {
			httputil.RenderError(w, http.StatusNotFound, httputil.ErrInvalidRequest)
			return
		}
		if errors.Is(err, room.ErrScheduleExists) {
			httputil.RenderError(w, http.StatusConflict, httputil.ErrScheduleExists)
			return
		}
		httputil.RenderError(w, http.StatusInternalServerError, httputil.ErrInternalServer)
		return
	}

	res := toDTO(create)
	httputil.RenderJSON(w, http.StatusCreated, CreateScheduleResponse{Schedule: res})
}
