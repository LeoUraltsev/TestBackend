package user

import (
	"context"
	"fmt"
	"sync"
	"time"

	userDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
)

//mockery:generate: true
type Repository interface {
	Create(ctx context.Context, user *userDomain.User) error
}

//mockery:generate: true
type TokenManager interface {
	Create(user *userDomain.User, ttl time.Duration) (string, error)
	Parse(tokenString string) (string, string, error)
}

type service struct {
	repo         Repository
	tokenManager TokenManager
	dummyUser    dummyUser
}

func NewService(repo Repository, manager TokenManager) *service {

	return &service{
		repo:         repo,
		tokenManager: manager,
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
	du, ok := s.dummyUser.users[role]
	s.dummyUser.mu.RUnlock()

	if ok {
		return s.tokenManager.Create(du, 15*time.Minute)
	}

	s.dummyUser.mu.Lock()
	defer s.dummyUser.mu.Unlock()

	du, ok = s.dummyUser.users[role]
	if ok {
		return s.tokenManager.Create(du, 15*time.Minute)
	}

	u, err := userDomain.CreateUser(email, role)
	if err != nil {
		return "", err
	}

	if err = s.repo.Create(ctx, u); err != nil {
		return "", err
	}

	s.dummyUser.users[role] = u

	return s.tokenManager.Create(u, 15*time.Minute)
}
