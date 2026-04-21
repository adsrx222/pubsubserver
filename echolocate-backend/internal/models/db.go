package models

import (
	"context"

	"cloud.google.com/go/firestore"
)

type User struct {
	UID         string `firestore:"uid"`
	Username    string `firestore:"username"`
	ImageSource string `firestore:"imageSource"`
	Bio         string `firestore:"bio"`
}

type DBClient struct {
	client *firestore.Client
}

func (s *DBClient) CreateUser(ctx context.Context, user User) error {
	_, err := s.client.Collection("users").Doc(user.UID).Set(ctx, user)
	return err
}

func (s *DBClient) UpdateUsername(ctx context.Context, client *Client, newUsername string) error {
	client.mu.RLock()
	defer client.mu.RUnlock()

	_, err := s.client.Collection("users").Doc(client.UID).Update(ctx, []firestore.Update{
		{
			Path:  "username",
			Value: newUsername,
		},
	})
	return err
}

func (s *DBClient) GetUser(uid string, ctx context.Context) (User, error) {
	doc, err := s.client.Collection("users").Doc(uid).Get(ctx)
	if err != nil {
		return User{}, err
	}

	var user User
	err = doc.DataTo(&user)
	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *DBClient) DeleteAccount(ctx context.Context, client *Client) error {
	client.mu.RLock()
	defer client.mu.RUnlock()

	_, err := s.client.Collection("users").Doc(client.UID).Delete(ctx)
	return err
}

func (s *DBClient) UpdatePFP(ctx context.Context, client *Client, imageSource string) error {
	client.mu.RLock()
	defer client.mu.RUnlock()

	_, err := s.client.Collection("users").Doc(client.UID).Update(ctx, []firestore.Update{
		{
			Path:  "imageSource",
			Value: imageSource,
		},
	})
	return err
}
