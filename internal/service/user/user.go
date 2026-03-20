package user

import (
	"context"
	"fmt"
	"sync"

	userDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
)

type Repository interface {
	Create(ctx context.Context, user *userDomain.User) error
}

type service struct {
	repo      Repository
	dummyUser dummyUser
}

func NewService(repo Repository) *service {

	return &service{
		repo: repo,
		dummyUser: dummyUser{
			users: make(map[string]*userDomain.User),
			mu:    sync.RWMutex{},
		},
	}
}

type dummyUser struct {
	users map[string]*userDomain.User
	mu    sync.RWMutex
}

func (s *service) DummyLogin(ctx context.Context, role string) (string, error) {
	email := fmt.Sprintf("%s@test.com", role)
	s.dummyUser.mu.RLock()
	defer s.dummyUser.mu.RUnlock()

	_, ok := s.dummyUser.users[email]
	if ok {
		return createJWT()
	}

	s.dummyUser.mu.Lock()
	defer s.dummyUser.mu.Unlock()

	u, err := userDomain.CreateUser(email, role)
	if err != nil {
		return "", err
	}

	if err = s.repo.Create(ctx, u); err != nil {
		return "", err
	}

	s.dummyUser.users[email] = u

	return createJWT()
}

// todo: заменить на полноценную реализацию jwt сейчас заглушка
func createJWT() (string, error) {
	return "jwt", nil
}
