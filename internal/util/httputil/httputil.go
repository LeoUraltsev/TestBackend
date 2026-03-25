package httputil

import (
	"encoding/json"
	"net/http"
)

type ErrMsg struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	ErrMsg ErrMsg `json:"error"`
}

var (
	ErrInvalidRequest = ErrMsg{
		Code:    "INVALID_REQUEST",
		Message: "invalid request",
	}
	ErrInternalServer = ErrMsg{
		Code:    "INTERNAL_ERROR",
		Message: "internal server error",
	}
	ErrScheduleExists = ErrMsg{
		Code:    "SCHEDULE_EXISTS",
		Message: "schedule for this room already exists and cannot be changed",
	}
	ErrSlotAlreadyBooked = ErrMsg{
		Code:    "SLOT_ALREADY_BOOKED",
		Message: "slot is already booked",
	}
)

func ParseJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}

func RenderJSON(w http.ResponseWriter, statusCode int, v interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return err
	}
	return nil
}

func RenderError(w http.ResponseWriter, statusCode int, errMsg ErrMsg) error {
	err := RenderJSON(w, statusCode, ErrorResponse{
		ErrMsg: errMsg,
	})
	if err != nil {
		return err
	}
	return nil
}
