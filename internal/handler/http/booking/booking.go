package booking

import (
	"context"
	"net/http"
	"strconv"

	domainBooking "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/middleware"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

const (
	defaultPageSize = 20
	defaultPage     = 1
)

type ServiceBooking interface {
	CreateBooking(
		ctx context.Context,
		slotID string,
		createConferenceLink bool,
	) (*domainBooking.Booking, error)
	ListBookings(ctx context.Context, page int, pageSize int) ([]*domainBooking.Booking, error)
	ExpectedBookingUser(ctx context.Context) ([]*domainBooking.Booking, error)
	CancelBooking(ctx context.Context, bookingID string) (*domainBooking.Booking, error)
}
type Handler struct {
	mux            *http.ServeMux
	serviceBooking ServiceBooking
	jwtManager     *jwt.Token
}

func NewHandler(mux *http.ServeMux, serviceUser ServiceBooking, jwtManager *jwt.Token) *Handler {
	return &Handler{
		mux:            mux,
		serviceBooking: serviceUser,
		jwtManager:     jwtManager,
	}
}

func (h *Handler) RegisterRoutes() {
	mw := middleware.NewAuthMiddleware(h.jwtManager)
	h.mux.Handle("GET /bookings/list", mw.Auth(h.bookingList))
	h.mux.Handle("POST /bookings/create", mw.Auth(h.bookingCreate))
	h.mux.Handle("GET /bookings/my", mw.Auth(h.bookingMy))
	h.mux.Handle("POST /bookings/{bookingId}/cancel", mw.Auth(h.bookingCancel))
}

func (h *Handler) bookingList(w http.ResponseWriter, r *http.Request) {
	var (
		page     int
		pageSize int
		err      error
	)

	p := r.URL.Query()  //Get("page")
	ps := r.URL.Query() //Get("pageSize")
	pValue, ok := p["page"]
	if !ok {
		page = defaultPage
	} else {
		page, err = strconv.Atoi(pValue[0])
		if err != nil {
			httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
			return
		}
	}
	psValue, ok := ps["pageSize"]
	if !ok {
		pageSize = defaultPageSize
	} else {
		pageSize, err = strconv.Atoi(psValue[0])
		if err != nil {
			httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
			return
		}
	}

	bookings, err := h.serviceBooking.ListBookings(r.Context(), page, pageSize)
	if err != nil {
		//todo: обработать все ошибки
		mapError(w, err)
		return
	}

	// todo: подумать о выносе в сервисный слой
	res := bookingListResponse{
		Bookings: toDTOs(bookings),
		Pagination: paginationDTO{
			Page:     page,
			PageSize: pageSize,
			Total:    len(bookings),
		},
	}
	httputil.RenderJSON(w, http.StatusOK, res)
}

func (h *Handler) bookingCreate(w http.ResponseWriter, r *http.Request) {
	var bookingReq bookingCreateRequest
	err := httputil.ParseJSON(w, r, &bookingReq)
	if err != nil {
		httputil.RenderError(w, http.StatusBadRequest, httputil.ErrInvalidRequest)
		return
	}

	booking, err := h.serviceBooking.CreateBooking(r.Context(), bookingReq.SlotId, bookingReq.CreateConferenceLink)
	if err != nil {
		mapError(w, err)
		return
	}

	res := bookingCreateResponse{Booking: toDTO(booking)}

	httputil.RenderJSON(w, http.StatusCreated, &res)
}

func (h *Handler) bookingMy(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.serviceBooking.ExpectedBookingUser(r.Context())
	if err != nil {
		mapError(w, err)
		return
	}

	res := bookingMyResponse{Booking: toDTOs(bookings)}
	httputil.RenderJSON(w, http.StatusOK, res)
}

func (h *Handler) bookingCancel(w http.ResponseWriter, r *http.Request) {
	pv := r.PathValue("bookingId")

	booking, err := h.serviceBooking.CancelBooking(r.Context(), pv)
	if err != nil {
		mapError(w, err)
		return
	}

	res := bookingCancelResponse{Booking: toDTO(booking)}
	httputil.RenderJSON(w, http.StatusOK, res)
}
