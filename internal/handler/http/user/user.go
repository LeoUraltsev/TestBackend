package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

//mockery:generate: true
type ServiceUser interface {
	DummyLogin(ctx context.Context, role string) (string, error)
}

type Handler struct {
	mux         *http.ServeMux
	serviceUser ServiceUser
}

func NewHandler(mux *http.ServeMux, serviceUser ServiceUser) *Handler {
	return &Handler{
		mux:         mux,
		serviceUser: serviceUser,
	}
}

func (h *Handler) RegisterRoutes() {
	h.mux.HandleFunc("POST /dummyLogin", h.dummyLogin)
}

func (h *Handler) dummyLogin(w http.ResponseWriter, r *http.Request) {
	//обработать ошибки 200, 400, 500
	ctx := r.Context()
	var req requestDummyLogin
	err := httputil.ParseJSON(w, r, &req)
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}
	token, err := h.serviceUser.DummyLogin(ctx, req.Role)
	if err != nil {
		if errors.Is(err, user.ErrInvalidRole) {
			httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
			return
		}
		httputil.RenderError(w, http.StatusInternalServerError, httputil.ErrInternalServer)
		return
	}

	httputil.RenderJSON(w, http.StatusOK, responseDummyLogin{
		Token: token,
	})
}
