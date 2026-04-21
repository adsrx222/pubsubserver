package models

import (
	"context"

	"firebase.google.com/go/auth"
)

type AuthService struct {
	AuthClient *auth.Client
}

type Authenticator interface {
	VerifyToken(ctx context.Context, tokenID string) (*auth.Token, error)
}

func (a *AuthService) VerifyToken(ctx context.Context, tokenID string) (*auth.Token, error) {
	return a.AuthClient.VerifyIDToken(ctx, tokenID)
}