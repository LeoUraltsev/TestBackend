package room

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	roomDomain "github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/room"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/service/room/mocks"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var log = slog.New(slog.NewJSONHandler(io.Discard, nil))

func TestServiceRoom_CreateRoom(t *testing.T) {
	ctx := context.Background()

	adminUser, _ := user.CreateDummyUser("admin")
	userUser, _ := user.CreateDummyUser("user")

	contextAdmin := contextutil.InsertInContextUser(ctx, adminUser.ID().String(), adminUser.Role().String())
	contextUser := contextutil.InsertInContextUser(ctx, userUser.ID().String(), userUser.Role().String())
	tests := []struct {
		name     string
		ctx      context.Context
		repoMock func() RepositoryRoom
		nameRoom string
		user     *user.User
		tokenTtl time.Duration
		err      error
		wantErr  bool
	}{
		{
			name: "success",
			ctx:  contextAdmin,
			repoMock: func() RepositoryRoom {
				repo := &mocks.MockRepositoryRoom{}
				repo.On("Save", contextAdmin, mock.Anything).Return(nil)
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
			ctx:  contextUser,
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

			repo := tt.repoMock()
			service := New(repo, log)
			room, err := service.CreateRoom(tt.ctx, tt.nameRoom, "", 0)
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

func TestServiceRoom_SuccessAllRoom(t *testing.T) {
	ctx := context.Background()
	repo := &mocks.MockRepositoryRoom{}

	room, err := roomDomain.CreateRoom("test", "test", 1)
	rooms := []*roomDomain.Room{room}
	repo.On("AllRooms", ctx).Return(rooms, nil)
	service := New(repo, log)

	roomsRes, err := service.AllRoom(ctx)
	assert.NoError(t, err)
	assert.Len(t, roomsRes, 1)
}
