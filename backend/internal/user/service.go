package user

import (
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repo IRepository
}

type IService interface {
	Create(name, email, password string) error
	GetByID(id uuid.UUID) (*User, error)
	GetAll() ([]User, error)
	GetByEmail(email string) (*User, error)
	Update(id uuid.UUID, user *User) error
	Delete(id uuid.UUID) error
}

func NewService(repo IRepository) IService {
	return &service{repo}
}

func (s *service) Create(name, email, password string) error {
	user, err := s.repo.GetByEmail(email)
	if err == nil {
		return errors.New("Usuari ja existent")
	}
	hashedPass, err := HashPassword(password)
	if err != nil {
		return err
	}
	user = NewUser(name, email, hashedPass)
	err = s.repo.Create(user)
	if err != nil {
		return err
	}
	return nil
}

func (s *service) GetByID(id uuid.UUID) (*User, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetAll() ([]User, error) {
	return s.repo.GetAll()
}

func (s *service) GetByEmail(email string) (*User, error) {
	return s.repo.GetByEmail(email)
}

func (s *service) Update(id uuid.UUID, user *User) error {
	return s.repo.Update(id, user)
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}
