package auth

import (
	"errors"

	"fractionalERP/backend/internal/user"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("credencials invàlides")
	ErrUserInactive       = errors.New("usuari desactivat")
)

// LoginResponse is the data returned after a successful login.
type LoginResponse struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type service struct {
	userService user.IService
	jwtManager  Manager
}

// IService defines the auth module's business operations.
type IService interface {
	Login(email, password string) (*LoginResponse, error)
}

// NewService creates a new auth service.
func NewService(userService user.IService, jwtManager Manager) IService {
	return &service{userService: userService, jwtManager: jwtManager}
}

// Login validates email/password and returns a JWT token.
func (s *service) Login(email, password string) (*LoginResponse, error) {
	u, err := s.userService.GetByEmail(email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !u.Active {
		return nil, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwtManager.GenerateAccessToken(u.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token: token,
		Name:  u.Name,
		Email: u.Email,
	}, nil
}
