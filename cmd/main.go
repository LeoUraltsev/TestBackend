package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/db/postgres"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/user/pg"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/user"
)

// todo: вынести в конфиг данные для сервера, бд и секретный ключ jwt
// todo: логирование
func main() {

	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("/_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	pgConfig := postgres.Config{
		Username:        "user",
		Password:        "pass",
		Host:            "localhost",
		Port:            "5432",
		Database:        "talking_booking",
		SSLMode:         "disable",
		MaxConnections:  10,
		MaxConnLifetime: 15 * time.Minute,
		MaxRetries:      3,
		RetryInterval:   30 * time.Second,
	}
	postgres, err := postgres.NewStorage(ctx, pgConfig)
	if err != nil {
		fmt.Printf("failed to connect to database: %v\n", err)
		return
	}

	userRepository := pg.NewUserRepository(postgres)

	jwtTokenManager := jwt.New([]byte("secret"))

	userService := user.NewService(userRepository, jwtTokenManager)

	mux.HandleFunc("/dummyLogin", func(w http.ResponseWriter, r *http.Request) {
		var role string
		err := json.NewDecoder(r.Body).Decode(&role)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		type response struct {
			Token string `json:"token"`
		}

		token, err := userService.DummyLogin(r.Context(), role)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}

		err = json.NewEncoder(w).Encode(response{
			Token: token,
		})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	})

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return
	}
}
