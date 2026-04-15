package auth

import (
	"firebase.google.com/go/auth"
)

type Authenticator interface {
	VerifyToken(token string) (*auth.Token, error)
}

type AuthService struct {
	client *auth.Client
}