package auth

import (
	"context"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
)

// Creates New Auth Service
func NewAuthService() (*AuthService, error) {
	ctx := context.Background()

    // using configs from context, create new firebase app
	app, err := firebase.NewApp(ctx, nil)
	if err != nil {
		return nil, err
	}

    // using context, create new firebase auth client
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}

	return &AuthService{client: client}, nil
}

// Using TokenID, returns token and/or error return
func (a *AuthService) VerifyToken(tokenID string) (*auth.Token, error) {
	return a.client.VerifyIDToken(context.Background(), tokenID)
}