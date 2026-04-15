package firebase

import (
	"context"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
)

// New Firestore Client. Uses FIREBASE_CONFIG from .env for config settings
func NewFirestoreService() (*FirestoreService, error) {
	ctx := context.Background()

	app, err := firebase.NewApp(ctx, nil)
	if err != nil {
		return nil, err
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	return &FirestoreService{
		client: client,
	}, nil
}

// Create New Firestore User from Client
func (s *FirestoreService) CreateUser(user User) error {
	_, err := s.client.Collection("users").Doc(user.UID).Set(context.Background(), user)
	return err
}

// Update Firestore Account from Client
func (s *FirestoreService) UpdateUsername(uid string, newUsername string) error {
	_, err := s.client.Collection("users").Doc(uid).Update(context.Background(), []firestore.Update{
		{
			Path:  "username",
			Value: newUsername,
		},
	})
	return err
}

// Return User Struct from firebase.go using Firestore Client
func (s *FirestoreService) GetUser(uid string) (User, error) {
	doc, err := s.client.Collection("users").Doc(uid).Get(context.Background())
	if err != nil {
		return User{}, err
	}

	var user User
	err = doc.DataTo(&user)
	return user, err
}

// Delete account from Firestore using Firestore Client
func (s *FirestoreService) DeleteAccount(uid string) error {
	_, err := s.client.Collection("users").Doc(uid).Delete(context.Background())
	return err
}

// Update imageSource (PFP Source) using Firestore Client
func (s *FirestoreService) UpdatePFP(uid string, imageSource string) error {
	_, err := s.client.Collection("users").Doc(uid).Update(context.Background(), []firestore.Update{
		{
			Path:  "imageSource",
			Value: imageSource,
		},
	})
	return err
}