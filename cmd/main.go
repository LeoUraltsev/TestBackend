package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/config"
	handlerBooking "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/booking"
	handlerRoom "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/room"
	handlerSchedule "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/schedule"
	handlerSlot "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/slot"
	handlerUser "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/handler/http/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	bookingPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/booking/pg"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/db/postgres"
	roomPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/room/pg"
	schedulePG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/schedule/pg"
	slotPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/slot/pg"
	userPG "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/repository/user/pg"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/booking"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/schedule"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/slot"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/user"
)

// todo: вынести в конфиг данные для сервера, бд и секретный ключ jwt
// todo: логирование
func main() {
	ctx := context.Background()
	log := initLogger()

	cfg, err := config.New()
	if err != nil {
		log.Error("failed to create config", slog.String("error", err.Error()))
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: mux,
	}

	storage, err := postgres.NewStorage(ctx, initPGConfig(cfg), log)
	if err != nil {
		log.Info("failed to connect to database", slog.String("err", err.Error()))
		return
	}
	txStorage := postgres.NewTxStorage(storage)

	userRepository := userPG.NewUserRepository(storage)
	roomRepository := roomPG.NewRoomRepository(storage)
	sheduleRepository := schedulePG.NewRepository(storage)
	slotRepository := slotPG.NewRepository(storage)
	bookingRepository := bookingPG.NewRepositoryBooking(storage)

	jwtTokenManager := jwt.New(cfg.JWTTokenSecret)

	//todo: привести нейминг к одному виду
	userService := user.NewService(userRepository, jwtTokenManager, log)
	roomService := room.New(roomRepository, log)
	scheduleService := schedule.NewServiceSchedule(sheduleRepository, slotRepository, log)
	bookingService := booking.NewServiceBooking(bookingRepository, slotRepository, txStorage, log)
	slotService := slot.NewServiceSlot(slotRepository, log)

	hu := handlerUser.NewHandler(mux, userService)
	hu.RegisterRoutes()

	hr := handlerRoom.NewHandler(mux, roomService, jwtTokenManager)
	hr.RegisterRoutes()

	hs := handlerSchedule.NewHandler(mux, jwtTokenManager, scheduleService)
	hs.RegisterRoutes()

	bs := handlerBooking.NewHandler(mux, bookingService, jwtTokenManager)
	bs.RegisterRoutes()

	hslot := handlerSlot.NewHandler(mux, jwtTokenManager, slotService)
	hslot.RegisterRoutes()

	log.Info("starting server", slog.String("addr", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", slog.String("err", err.Error()))
		return
	}
}

func initPGConfig(cfg *config.Config) postgres.Config {
	return postgres.Config{
		Username:        cfg.PGUSer,
		Password:        cfg.PGPass,
		Host:            cfg.PGHost,
		Port:            cfg.PGPort,
		Database:        cfg.PGdb,
		SSLMode:         cfg.PGSSLMode,
		MaxConnections:  cfg.PGMaxConnections,
		MaxConnLifetime: cfg.PGMaxConnLifetime,
		MaxRetries:      cfg.PGMaxConnRetries,
		RetryInterval:   cfg.PGRetryInterval,
	}
}

func initLogger() *slog.Logger {
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})
	return slog.New(logHandler)
}
