package room

import (
	"context"
	"fmt"
	"log/slog"

	roomDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
)

//mockery:generate: true
type RepositoryRoom interface {
	Save(ctx context.Context, room *roomDomain.Room) error
	AllRooms(ctx context.Context) ([]*roomDomain.Room, error)
}

//mockery:generate: true
type jwtParser interface {
	Parse(token string) (string, string, error)
}

type ServiceRoom struct {
	repository RepositoryRoom
	jwtParser  jwtParser
	log        *slog.Logger
}

// todo: удалить jwtParser, переписать методы чтобы принимали все необходимое от handler, парсинг токена переложить на middleware
func New(repo RepositoryRoom, parser jwtParser, log *slog.Logger) *ServiceRoom {
	return &ServiceRoom{
		repository: repo,
		jwtParser:  parser,
		log:        log,
	}
}

func (r *ServiceRoom) CreateRoom(
	ctx context.Context,
	name string,
	description string,
	capacity int,
) (*roomDomain.Room, error) {
	/*
		1. достать id пользователя и role из токена (токен приходит вместе с контекстом)
		2. проверить role
		3. Создать комнату
		4. Сохранить комнату в базу
	*/
	log := r.log.With(slog.String("name", name))
	log.Info("creating room")
	token, ok := contextutil.TokenFromContext(ctx)
	if !ok {
		log.Error("could not get token from context")
		return nil, fmt.Errorf("no token in context")
	}

	//todo: пока верю данным из токена, останется время реализовать проверку соответствия роли у пользователя и существования самого пользователя
	userId, role, err := r.jwtParser.Parse(token)
	if err != nil {
		return nil, err
	}

	ok, err = user.RoleAdmin.HasRole(role)
	if err != nil {
		log.Error("error creating room",
			slog.String("err", err.Error()),
			slog.String("userId", userId),
			slog.String("role", role),
		)
		return nil, err
	}
	if !ok {
		return nil, roomDomain.ErrAccessDenied
	}

	room, err := roomDomain.CreateRoom(name, description, capacity)
	if err != nil {
		log.Error("error creating room",
			slog.String("err", err.Error()),
			slog.String("userId", userId),
			slog.String("role", role),
		)
		return nil, err
	}

	if err = r.repository.Save(ctx, room); err != nil {
		log.Error("error creating room",
			slog.String("err", err.Error()))
		return nil, err
	}

	log.Info("successfully created room", slog.String("roomId", room.ID().String()))
	return room, nil
}

func (r *ServiceRoom) AllRoom(ctx context.Context) ([]*roomDomain.Room, error) {
	log := r.log
	log.Info("getting all rooms")
	rooms, err := r.repository.AllRooms(ctx)
	if err != nil {
		log.Error("error getting all rooms",
			slog.String("err", err.Error()),
		)
		return nil, err
	}
	log.Info("success get all rooms", slog.Int("counts roo,", len(rooms)))
	return rooms, nil
}
