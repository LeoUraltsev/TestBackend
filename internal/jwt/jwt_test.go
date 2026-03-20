package jwt

import (
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/stretchr/testify/assert"
)

func TestToken_CreateAndValid(t *testing.T) {
	token := New([]byte("super-secret"))
	anotherToken := New([]byte("another-secret"))
	userAdmin, _ := user.CreateUser("admin@test.com", "admin")
	userUser, _ := user.CreateUser("user@test.com", "user")

	t.Run("valid token for admin", func(t *testing.T) {
		tokenString, err := token.Create(userAdmin, 15*time.Minute)
		assert.NoError(t, err)
		assert.NotEmpty(t, tokenString)

		id, role, err := token.Parse(tokenString)
		assert.NoError(t, err)
		assert.Equal(t, userAdmin.ID().String(), id)
		assert.Equal(t, userAdmin.Role().String(), role)
	})

	t.Run("valid token for user", func(t *testing.T) {
		tokenString, err := token.Create(userUser, 15*time.Minute)
		assert.NoError(t, err)
		assert.NotEmpty(t, tokenString)

		id, role, err := token.Parse(tokenString)
		assert.NoError(t, err)
		assert.Equal(t, userUser.ID().String(), id)
		assert.Equal(t, userUser.Role().String(), role)
	})

	t.Run("secret fail", func(t *testing.T) {
		tokenString, _ := token.Create(userAdmin, 15*time.Minute)
		id, role, err := anotherToken.Parse(tokenString)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrTokenNotValid)
		assert.Equal(t, "", id)
		assert.Equal(t, "", role)
	})

	t.Run("expired token", func(t *testing.T) {
		tokenString, _ := token.Create(userAdmin, time.Microsecond)
		time.Sleep(time.Microsecond)
		id, role, err := token.Parse(tokenString)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrTokenExpired)
		assert.Equal(t, "", id)
		assert.Equal(t, "", role)
	})
}
