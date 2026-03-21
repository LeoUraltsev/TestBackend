package pg

import (
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
)

// todo: начать использовать мапперы
func toDomain(u *User) (*user.User, error) {
	email, err := user.NewEmail(u.email)
	if err != nil {
		return nil, err
	}

	role, err := user.NewRole(u.role)
	if err != nil {
		return nil, err
	}

	return user.NewUser(u.id, email, role, u.createdAt), nil
}

func toModel(u *user.User) *User {
	return &User{
		id:        u.ID(),
		email:     u.Email().String(),
		role:      u.Role().String(),
		createdAt: u.CreatedAt(),
	}
}
