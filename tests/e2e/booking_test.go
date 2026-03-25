package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const defaultBaseURL = "http://localhost:8080"

type tokenResponse struct {
	Token string `json:"token"`
}

type createRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
}

type createRoomResponse struct {
	Room roomDTO `json:"room"`
}

type roomDTO struct {
	Id string `json:"id"`
}

type createScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type slotDTO struct {
	Id     string    `json:"id"`
	RoomId string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type slotListResponse struct {
	Slots []slotDTO `json:"slots"`
}

type bookingCreateRequest struct {
	SlotId               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type bookingDTO struct {
	Id             string    `json:"id"`
	SlotId         string    `json:"slotId"`
	UserId         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

type bookingCreateResponse struct {
	Booking bookingDTO `json:"booking"`
}

type bookingMyResponse struct {
	Booking []bookingDTO `json:"booking"`
}

type httpResponse struct {
	StatusCode int
	Body       []byte
}

func doJson(t *testing.T, client *http.Client, method, url string, token string, body any) httpResponse {
	t.Helper()

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return httpResponse{StatusCode: resp.StatusCode, Body: append([]byte(nil), respBytes...)}
}

func dymmuLogin(t *testing.T, client *http.Client, baseURL, role string) string {
	t.Helper()

	url := baseURL + "/dummyLogin"
	resp := doJson(t, client, http.MethodPost, url, "", map[string]string{"role": role})
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var tr tokenResponse
	err := json.Unmarshal(resp.Body, &tr)
	require.NoError(t, err)

	assert.NotEmpty(t, tr.Token)
	return tr.Token
}

func postRoomCreate(t *testing.T, client *http.Client, baseURL, token, name string) string {
	t.Helper()

	url := baseURL + "/rooms/create"
	httpResp := doJson(t, client, http.MethodPost, url, token, createRoomRequest{
		Name:        name,
		Description: "",
		Capacity:    0,
	})
	require.Equal(t, http.StatusCreated, httpResp.StatusCode)

	var roomResp createRoomResponse
	err := json.Unmarshal(httpResp.Body, &roomResp)
	require.NoError(t, err)

	require.NotEmpty(t, roomResp.Room.Id)
	return roomResp.Room.Id
}

func postScheduleCreate(t *testing.T, client *http.Client, baseURL, token, roomID string, req createScheduleRequest) {
	t.Helper()

	url := fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID)
	resp := doJson(t, client, http.MethodPost, url, token, req)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

}

func getAvailableSlots(t *testing.T, client *http.Client, baseURL, token, roomID, date string) slotListResponse {
	t.Helper()

	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, date)
	httpResp := doJson(t, client, http.MethodGet, url, token, nil)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)

	var slotsResp slotListResponse
	err := json.Unmarshal(httpResp.Body, &slotsResp)
	require.NoError(t, err)

	return slotsResp
}

func postBookingCreate(t *testing.T, client *http.Client, baseURL, token, slotID string) bookingCreateResponse {
	t.Helper()

	url := baseURL + "/bookings/create"
	httpResp := doJson(t, client, http.MethodPost, url, token, bookingCreateRequest{
		SlotId:               slotID,
		CreateConferenceLink: false,
	})
	require.Equal(t, http.StatusCreated, httpResp.StatusCode)

	var bookingResp bookingCreateResponse
	err := json.Unmarshal(httpResp.Body, &bookingResp)
	assert.NoError(t, err)
	require.NotEmpty(t, bookingResp.Booking.Id)
	return bookingResp
}

func getBookingsMy(t *testing.T, client *http.Client, baseURL, token string) bookingMyResponse {
	t.Helper()

	url := baseURL + "/bookings/my"
	httpResp := doJson(t, client, http.MethodGet, url, token, nil)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)

	var myResp bookingMyResponse
	err := json.Unmarshal(httpResp.Body, &myResp)
	require.NoError(t, err)
	return myResp
}

func containsBookingID(bookings []bookingDTO, bookingID string) bool {
	for _, b := range bookings {
		if b.Id == bookingID {
			return true
		}
	}
	return false
}

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	baseURL := defaultBaseURL

	client := &http.Client{}

	adminToken := dymmuLogin(t, client, baseURL, "admin")
	userToken := dymmuLogin(t, client, baseURL, "user")

	roomName := fmt.Sprintf("testing-room-%s", time.Now().UTC().Format("2006-01-02 15:04:05"))
	roomID := postRoomCreate(t, client, baseURL, adminToken, roomName)

	scheduleReq := createScheduleRequest{
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "10:00",
		EndTime:    "10:30",
	}
	postScheduleCreate(t, client, baseURL, adminToken, roomID, scheduleReq)

	nowUTC := time.Now().UTC()

	var chosseSlot slotDTO
	for i := 0; i < 7; i++ {
		date := nowUTC.AddDate(0, 0, i).Format("2006-01-02")
		resp := getAvailableSlots(t, client, baseURL, userToken, roomID, date)

		for _, s := range resp.Slots {
			if s.Start.UTC().After(nowUTC) {
				chosseSlot = s
				break
			}
		}

		if chosseSlot.Id != "" {
			break
		}
	}

	require.NotEmpty(t, chosseSlot.Id)

	slotsBefore := getAvailableSlots(t, client, baseURL, userToken, roomID, chosseSlot.Start.Format("2006-01-02"))
	foundBefore := false
	for _, s := range slotsBefore.Slots {
		if s.Id == chosseSlot.Id {
			foundBefore = true
			break
		}
	}
	require.True(t, foundBefore)

	createdBooking := postBookingCreate(t, client, baseURL, userToken, chosseSlot.Id)
	require.Equal(t, createdBooking.Booking.Status, "active")

	slotsAfter := getAvailableSlots(t, client, baseURL, userToken, roomID, chosseSlot.Start.Format("2006-01-02"))
	for _, s := range slotsAfter.Slots {
		require.NotEqual(t, s.Id, chosseSlot.Id)
	}

	my := getBookingsMy(t, client, baseURL, userToken)
	ok := containsBookingID(my.Booking, createdBooking.Booking.Id)
	require.True(t, ok)
}

type bookingCancelResponse struct {
	Booking bookingDTO `json:"booking"`
}

func postCancelBooking(t *testing.T, client *http.Client, baseURL string, token string, bookingID string) bookingCancelResponse {
	t.Helper()

	url := baseURL + fmt.Sprintf("/bookings/%s/cancel", bookingID)
	httpResp := doJson(t, client, http.MethodPost, url, token, nil)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)

	var bookingCancelResp bookingCancelResponse
	err := json.Unmarshal(httpResp.Body, &bookingCancelResp)
	assert.NoError(t, err)
	require.NotEmpty(t, bookingCancelResp.Booking.Id)
	return bookingCancelResp
}

func TestE2E_CancelScheduleBooking(t *testing.T) {
	baseURL := defaultBaseURL

	client := &http.Client{}

	adminToken := dymmuLogin(t, client, baseURL, "admin")
	userToken := dymmuLogin(t, client, baseURL, "user")

	roomName := fmt.Sprintf("testing-room-cancel-%s", time.Now().UTC().Format("2006-01-02 15:04:05"))
	roomID := postRoomCreate(t, client, baseURL, adminToken, roomName)

	scheduleReq := createScheduleRequest{
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "10:00",
		EndTime:    "10:30",
	}
	postScheduleCreate(t, client, baseURL, adminToken, roomID, scheduleReq)

	nowUTC := time.Now().UTC()

	var chosseSlot slotDTO
	for i := 0; i < 7; i++ {
		date := nowUTC.AddDate(0, 0, i).Format("2006-01-02")
		resp := getAvailableSlots(t, client, baseURL, userToken, roomID, date)

		for _, s := range resp.Slots {
			if s.Start.UTC().After(nowUTC) {
				chosseSlot = s
				break
			}
		}

		if chosseSlot.Id != "" {
			break
		}
	}

	require.NotEmpty(t, chosseSlot.Id)

	slotsBefore := getAvailableSlots(t, client, baseURL, userToken, roomID, chosseSlot.Start.Format("2006-01-02"))
	foundBefore := false
	for _, s := range slotsBefore.Slots {
		if s.Id == chosseSlot.Id {
			foundBefore = true
			break
		}
	}
	require.True(t, foundBefore)

	createdBooking := postBookingCreate(t, client, baseURL, userToken, chosseSlot.Id)
	require.Equal(t, "active", createdBooking.Booking.Status)

	booking := postCancelBooking(t, client, baseURL, userToken, createdBooking.Booking.Id)
	require.Equal(t, "cancelled", booking.Booking.Status)

	booking2 := postCancelBooking(t, client, baseURL, userToken, createdBooking.Booking.Id)
	require.Equal(t, "cancelled", booking2.Booking.Status)

}
