package user

import "github.com/google/uuid"

type User struct {
	ID       uuid.UUID
	Name     string
	Email    string
	Password string
	Active   bool
}

func NewUser(name, email, password string) *User {
	return &User{
		ID:       uuid.New(),
		Name:     name,
		Email:    email,
		Password: password,
		Active:   true,
	}
}
