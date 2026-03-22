package room

import (
	"context"
	"errors"
	"net/http"

	roomDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/middleware"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

type ServiceRoom interface {
	AllRoom(ctx context.Context) ([]*roomDomain.Room, error)
	CreateRoom(
		ctx context.Context,
		name string,
		description string,
		capacity int,
	) (*roomDomain.Room, error)
}

type Handler struct {
	mux         *http.ServeMux
	serviceUser ServiceRoom
	jwtManager  *jwt.Token
}

func NewHandler(mux *http.ServeMux, serviceUser ServiceRoom, jwtManager *jwt.Token) *Handler {
	return &Handler{
		mux:         mux,
		serviceUser: serviceUser,
		jwtManager:  jwtManager,
	}
}

func (h *Handler) RegisterRoutes() {
	mw := middleware.NewAuthMiddleware(h.jwtManager)
	h.mux.Handle("GET /rooms/list", mw.Auth(h.getList))
	h.mux.Handle("POST /rooms/create", mw.Auth(h.create))
}

func (h *Handler) getList(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.serviceUser.AllRoom(r.Context())
	if err != nil {
		httputil.RenderError(w, http.StatusInternalServerError, httputil.ErrInternalServer)
		return
	}
	res := toDTOList(rooms)
	httputil.RenderJSON(w, http.StatusOK, listRoomsResponse{
		Rooms: res,
	})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	err := httputil.ParseJSON(w, r, &req)
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	room, err := h.serviceUser.CreateRoom(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		if errors.Is(err, roomDomain.ErrAccessDenied) {
			httputil.RenderError(w, http.StatusForbidden, httputil.ErrInvalidRequest)
			return
		}

		httputil.RenderError(w, http.StatusInternalServerError, httputil.ErrInternalServer)
		return
	}

	res := toDTO(room)

	httputil.RenderJSON(w, http.StatusCreated, createRoomResponse{res})
}
