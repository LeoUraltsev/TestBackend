package user

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/user/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var log = slog.New(slog.NewJSONHandler(io.Discard, nil))

func Test_service_DummyLogin(t *testing.T) {
	ctx := context.Background()
	tknMng := jwt.New([]byte("secret"))

	tests := []struct {
		name    string
		role    string
		wantErr bool
		err     error
	}{
		{
			name:    "Success",
			role:    "admin",
			wantErr: false,
			err:     nil,
		},
		{
			name:    "invalid role",
			role:    "test",
			wantErr: true,
			err:     user.ErrInvalidRole,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.MockRepository{}
			if !tt.wantErr {
				repo.On("Save", ctx, mock.
					AnythingOfType("*user.User")).
					Return(nil)
			}

			service := NewService(repo, tknMng, log)
			token, err := service.DummyLogin(ctx, tt.role)

			if tt.wantErr {
				assert.ErrorIs(t, err, tt.err)
				assert.Empty(t, token)
				return
			}

			assert.NoError(t, err)
			assert.NotEmpty(t, token)

			id, role, err := tknMng.Parse(token)
			assert.NoError(t, err)
			assert.Equal(t, tt.role, role)
			assert.NotEmpty(t, id)
		})
	}

}

func Test_service_DummyLoginCorrectUUID(t *testing.T) {
	ctx := context.Background()
	tknMng := jwt.New([]byte("secret"))
	repo := &mocks.MockRepository{}

	repo.On("Save", ctx, mock.
		AnythingOfType("*user.User")).
		Return(nil)

	service := NewService(repo, tknMng, log)

	token1, err := service.DummyLogin(ctx, "user")
	assert.NoError(t, err)
	id1, _, _ := tknMng.Parse(token1)

	token2, err := service.DummyLogin(ctx, "user")
	assert.NoError(t, err)
	id2, _, _ := tknMng.Parse(token2)

	assert.Equal(t, id1, id2)
}
