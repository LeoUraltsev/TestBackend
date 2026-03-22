package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	handlerRoom "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/room"
	handlerUser "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/db/postgres"
	roomPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/room/pg"
	userPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/user/pg"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/user"
)

// todo: вынести в конфиг данные для сервера, бд и секретный ключ jwt
// todo: логирование
func main() {
	ctx := context.Background()
	log := initLogger()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	storage, err := postgres.NewStorage(ctx, initPGConfig())
	if err != nil {
		fmt.Printf("failed to connect to database: %v\n", err)
		return
	}

	userRepository := userPG.NewUserRepository(storage)
	roomRepository := roomPG.NewRoomRepository(storage)

	jwtTokenManager := jwt.New([]byte("secret"))

	userService := user.NewService(userRepository, jwtTokenManager, log)
	roomService := room.New(roomRepository, jwtTokenManager, log)

	hu := handlerUser.NewHandler(mux, userService)
	hu.RegisterRoutes()

	hr := handlerRoom.NewHandler(mux, roomService, jwtTokenManager)
	hr.RegisterRoutes()

	log.Info("starting server", slog.String("addr", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", slog.String("err", err.Error()))
		return
	}
}

func initPGConfig() postgres.Config {
	return postgres.Config{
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
}

func initLogger() *slog.Logger {
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})
	return slog.New(logHandler)
}
