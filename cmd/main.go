package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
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
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})
	log := slog.New(logHandler)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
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

	userService := user.NewService(userRepository, jwtTokenManager, log)

	mux.HandleFunc("POST /dummyLogin", func(w http.ResponseWriter, r *http.Request) {
		type loginRequest struct {
			Role string `json:"role"`
		}
		var request loginRequest
		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		type response struct {
			Token string `json:"token"`
		}

		token, err := userService.DummyLogin(r.Context(), request.Role)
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
	log.Info("starting server", slog.String("addr", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", slog.String("err", err.Error()))
		return
	}
}
