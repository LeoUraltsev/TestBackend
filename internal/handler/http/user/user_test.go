package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/user/mocks"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandler_dummyLogin(t *testing.T) {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30"

	t.Run("успешное получение токена", func(t *testing.T) {
		mux := http.NewServeMux()
		service := mocks.MockServiceUser{}
		service.On("DummyLogin", mock.Anything, mock.Anything).Return(token, nil)
		handler := NewHandler(mux, &service)
		handler.RegisterRoutes()

		reqBody := `{"role": "admin"}`
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		var resp responseDummyLogin
		err := json.NewDecoder(rr.Body).Decode(&resp)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NoError(t, err)
		assert.Equal(t, resp.Token, token)
	})

	t.Run("неверная роль", func(t *testing.T) {
		mux := http.NewServeMux()
		service := mocks.MockServiceUser{}
		service.On("DummyLogin", mock.Anything, mock.Anything).Return("", user.ErrInvalidRole)
		handler := NewHandler(mux, &service)
		handler.RegisterRoutes()
		reqBody := `{"role": "incorrect"}`
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		var resp httputil.ErrorResponse
		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, httputil.ErrInvalidRequest, resp.ErrMsg)
	})

	t.Run("невалидный json", func(t *testing.T) {
		mux := http.NewServeMux()
		service := mocks.MockServiceUser{}

		handler := NewHandler(mux, &service)
		handler.RegisterRoutes()
		reqBody := `{"role": ""`
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		var resp httputil.ErrorResponse
		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, httputil.ErrInvalidRequest, resp.ErrMsg)
	})

	t.Run("внутрянняя ошибка", func(t *testing.T) {
		mux := http.NewServeMux()
		service := mocks.MockServiceUser{}
		internalErr := errors.New("internal server error")
		service.On("DummyLogin", mock.Anything, mock.Anything).Return("", internalErr)
		handler := NewHandler(mux, &service)
		handler.RegisterRoutes()
		reqBody := `{"role": "incorrect"}`
		req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		var resp httputil.ErrorResponse
		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Equal(t, httputil.ErrInternalServer, resp.ErrMsg)
	})

}
