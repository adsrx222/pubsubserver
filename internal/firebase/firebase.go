package firebase

import (
	"cloud.google.com/go/firestore"
)

type UserStore interface {
	CreateUser(user User) error
	UpdateUsername(uid string, newUsername string) error
	GetUser(uid string) (User, error)
	DeleteAccount(uid string) error
	UpdatePFP(uid string, imageSource string) error
}

type FirestoreService struct {
	client *firestore.Client
}

type User struct {
	UID         string `firestore:"uid"`
	Username    string `firestore:"username"`
	ImageSource string `firestore:"imageSource"`
	Bio         string `firestore:"bio"`
}
