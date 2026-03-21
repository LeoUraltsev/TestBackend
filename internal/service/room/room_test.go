package room

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/room/mocks"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var log = slog.New(slog.NewJSONHandler(io.Discard, nil))

func TestServiceRoom_CreateRoom(t *testing.T) {
	ctx := context.Background()
	tknMng := jwt.New([]byte("secret"))
	adminUser, _ := user.CreateDummyUser("admin")
	userUser, _ := user.CreateDummyUser("user")

	tests := []struct {
		name     string
		repoMock func() RepositoryRoom
		nameRoom string
		user     *user.User
		tokenTtl time.Duration
		err      error
		wantErr  bool
	}{
		{
			name: "success",
			repoMock: func() RepositoryRoom {
				repo := &mocks.MockRepositoryRoom{}
				repo.On("Save", ctx, mock.Anything).Return(nil)
				return repo
			},
			tokenTtl: time.Hour,
			user:     adminUser,
			nameRoom: "test",
			wantErr:  false,
			err:      nil,
		},
		{
			name: "role not admin",
			repoMock: func() RepositoryRoom {
				repo := &mocks.MockRepositoryRoom{}
				return repo
			},
			tokenTtl: time.Hour,
			user:     userUser,
			nameRoom: "test",
			wantErr:  true,
			err:      fmt.Errorf("access denied"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tkn, err := tknMng.Create(tt.user, tt.tokenTtl)
			require.NoError(t, err)

			ctx = contextutil.InsertInContextToken(ctx, tkn)
			repo := tt.repoMock()
			service := New(repo, tknMng, log)
			room, err := service.CreateRoom(ctx, tt.nameRoom, "", 0)

			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.err.Error())
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.nameRoom, room.Name().String())

		})
	}
}
