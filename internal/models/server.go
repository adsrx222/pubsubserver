package models

type Server struct {
	Auth   *AuthService
	Broker *NatsBroker
	Hub    *Hub
}
