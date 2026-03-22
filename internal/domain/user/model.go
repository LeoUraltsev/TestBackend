package user

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRole  = errors.New("invalid role")
	ErrInvalidEmail = errors.New("invalid email")

	ErrRoleNotSupport = errors.New("role not support in dummy")
)

type User struct {
	id        uuid.UUID
	email     Email
	role      Role
	createdAt time.Time
}

func NewUser(id uuid.UUID, email Email, role Role, createdAt time.Time) *User {
	return &User{
		id:        id,
		email:     email,
		role:      role,
		createdAt: createdAt.UTC(),
	}
}

func CreateUser(email string, role string) (*User, error) {
	id, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}
	e, err := NewEmail(email)
	if err != nil {
		return nil, err
	}

	r, err := NewRole(role)
	if err != nil {
		return nil, err
	}

	createdAt := time.Now().UTC()

	return NewUser(id, e, r, createdAt), nil
}

var (
	DummyUserID     = "f97d4da9-2ff1-4639-8d27-453261c131bb"
	DummyUserEmail  = Email("dummyuser@test.com")
	DummyAdminID    = "ea1d6412-ca25-4c35-8fb2-25a3ba8ed698"
	DummyAdminEmail = Email("dummyadmin@test.com")
)

func CreateDummyUser(role string) (*User, error) {
	var id uuid.UUID
	var email Email
	r, err := NewRole(role)
	if err != nil {
		return nil, err
	}
	switch r {
	case RoleAdmin:
		id = uuid.MustParse(DummyAdminID)
		email = DummyAdminEmail
	case RoleUser:
		id = uuid.MustParse(DummyUserID)
		email = DummyUserEmail
	default:
		return nil, ErrRoleNotSupport
	}
	return NewUser(id, email, r, time.Now().UTC()), nil
}

// Email создавать через NewEmail для валидации
type Email string

// Role создавать через NewRole для валидации
type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

func NewRole(role string) (Role, error) {
	r := Role(role)
	switch r {
	case RoleAdmin, RoleUser:
		return r, nil
	default:
		return "", ErrInvalidRole
	}
}

func NewEmail(email string) (Email, error) {
	// todo: если останется время сделать нормальную валидацию
	if email == "" {
		return "", ErrInvalidEmail
	}
	return Email(email), nil
}

func (u *User) ID() uuid.UUID {
	return u.id
}

func (u *User) Email() Email {
	return u.email
}

func (u *User) Role() Role {
	return u.role
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt.UTC()
}

func (e Email) String() string {
	return string(e)
}

func (r Role) String() string {
	return string(r)
}

func (r Role) HasRole(role string) (bool, error) {
	checkRole, err := NewRole(role)
	if err != nil {
		return false, err
	}
	return checkRole == r, nil
}
