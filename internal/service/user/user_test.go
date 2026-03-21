package user

import (
	"context"
	"sync"
	"testing"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/user/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func Test_service_DummyLogin(t *testing.T) {
	ctx := context.Background()
	repo := &mocks.MockRepository{}
	tknMng := jwt.New([]byte("secret"))

	repo.On("Create", ctx, mock.
		AnythingOfType("*user.User")).
		Return(nil)

	service := NewService(repo, tknMng)

	token, err := service.DummyLogin(ctx, "admin")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	repo.AssertExpectations(t)

	id, role, err := tknMng.Parse(token)
	assert.NoError(t, err)
	assert.Equal(t, "admin", role)
	assert.NotEmpty(t, id)

	user, ok := service.dummyUser.users[role]
	assert.True(t, ok)
	assert.NotNil(t, user)
	assert.Equal(t, role, user.Role().String())
	assert.Equal(t, id, user.ID().String())

}

func Test_service_DummyLoginCountCreating(t *testing.T) {
	ctx := context.Background()
	repo := &mocks.MockRepository{}
	tknMng := jwt.New([]byte("secret"))

	repo.On("Create", ctx, mock.
		AnythingOfType("*user.User")).
		Return(nil)

	service := NewService(repo, tknMng)

	t.Run("Write in repository", func(t *testing.T) {
		wg := &sync.WaitGroup{}
		for i := range 10_000 {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, err := service.DummyLogin(ctx, "admin")
				assert.NoError(t, err)
				_, err = service.DummyLogin(ctx, "user")
				assert.NoError(t, err)

			}(i)
		}
		wg.Wait()
		repo.AssertNumberOfCalls(t, "Create", 2)
	})

	t.Run("user id not change", func(t *testing.T) {
		userID := service.dummyUser.users["user"]
		_, _ = service.DummyLogin(ctx, "user")
		userID2 := service.dummyUser.users["user"]
		assert.Equal(t, userID, userID2)
	})

}
