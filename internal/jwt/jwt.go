package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/domain/user"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

var (
	ErrTokenExpired  = errors.New("token expired")
	ErrTokenNotValid = errors.New("token not valid")
	ErrUnknownToken  = errors.New("unknown token")
)

type Token struct {
	secret []byte
}

type UserClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwtv5.RegisteredClaims
}

func New(secret []byte) *Token {
	return &Token{
		secret: secret,
	}
}

func (t *Token) Create(user *user.User, ttl time.Duration) (string, error) {
	claims := UserClaims{
		user.ID().String(),
		user.Role().String(),
		jwtv5.RegisteredClaims{
			ExpiresAt: jwtv5.NewNumericDate(time.Now().UTC().Add(ttl)),
		},
	}

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	ss, err := token.SignedString(t.secret)
	if err != nil {
		return "", err
	}

	return ss, nil
}

func (t *Token) Parse(tokenString string) (string, string, error) {
	tkn, err := jwtv5.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwtv5.Token) (any, error) {
		return t.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwtv5.ErrTokenExpired) {
			return "", "", ErrTokenExpired
		}
		return "", "", ErrTokenNotValid
	}
	claims, ok := tkn.Claims.(*UserClaims)
	if !ok {
		return "", "", ErrUnknownToken
	}
	fmt.Println(claims.UserID, claims.Role)

	return claims.UserID, claims.Role, nil
}

func (t *Token) Validate(tokenString string) interface{} {
	token, err := jwtv5.Parse(tokenString, func(token *jwtv5.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, ErrTokenNotValid
		}
		return t.secret, nil
	})

	if err != nil {
		return err
	}

	if !token.Valid {
		return ErrTokenNotValid
	}

	return nil
}
