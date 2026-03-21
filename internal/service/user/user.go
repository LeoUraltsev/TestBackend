package user

import (
	"context"
	"log/slog"
	"time"

	userDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
)

//mockery:generate: true
type Repository interface {
	Save(ctx context.Context, user *userDomain.User) error
}

//mockery:generate: true
type TokenManager interface {
	Create(user *userDomain.User, ttl time.Duration) (string, error)
	Parse(tokenString string) (string, string, error)
}

type service struct {
	repo         Repository
	tokenManager TokenManager
	log          *slog.Logger
}

func NewService(repo Repository, manager TokenManager, log *slog.Logger) *service {

	return &service{
		repo:         repo,
		tokenManager: manager,
		log:          log,
	}
}

func (s *service) DummyLogin(ctx context.Context, role string) (string, error) {
	log := s.log.With("role", role)
	log.Info("dummy login started")

	user, err := userDomain.CreateDummyUser(role)
	if err != nil {
		log.Error("failed create user", slog.String("err", err.Error()))
		return "", err
	}

	if err = s.repo.Save(ctx, user); err != nil {
		log.Error(
			"failed save user",
			slog.String("err", err.Error()),
			slog.String("id", user.ID().String()),
			slog.String("role", role),
		)
		return "", err
	}
	log.Info(
		"dummy login finished",
		slog.String("id", user.ID().String()),
		slog.String("role", role),
	)

	token, err := s.tokenManager.Create(user, time.Hour)
	if err != nil {
		log.Error("failed create token",
			slog.String("err", err.Error()),
			slog.String("id", user.ID().String()),
			slog.String("role", role),
		)
		return "", err
	}
	return token, nil
}
