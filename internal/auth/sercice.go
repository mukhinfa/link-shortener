package auth

import (
	"errors"
	"log"

	"github.com/muhinfa/link-shortener/internal/user"
	"github.com/muhinfa/link-shortener/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(user *user.User) (*user.User, error)
	FindByEmail(email string) (*user.User, error)
}

type JWT interface {
	Create(data jwt.JWTData) (string, error)
}

type AuthService struct {
	UserRepository
	JWT
}

func NewAuthService(userRepository UserRepository, jwt JWT) *AuthService {
	return &AuthService{
		UserRepository: userRepository,
		JWT:            jwt,
	}
}

func (s *AuthService) Register(email, password, name string) (string, error) {
	existedUser, _ := s.FindByEmail(email)
	if existedUser != nil {
		return "", errors.New(ErrUserExists)
	}
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user := &user.User{
		Email:    email,
		Password: string(hashedPass),
		Name:     name,
	}
	_, err = s.UserRepository.Create(user)
	if err != nil {
		log.Printf("failed to create user: %v", err)
		return "", err
	}
	return s.generateToken(email)
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, _ := s.FindByEmail(email)
	if user == nil {
		return "", errors.New(ErrWrongCredientials)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New(ErrWrongCredientials)
	}
	return s.generateToken(email)
}

func (s *AuthService) generateToken(email string) (string, error) {
	token, err := s.JWT.Create(jwt.JWTData{
		Email: email,
	})
	if err != nil {
		log.Printf("failed to create JWT: %v", err)
		return "", errors.New(ErrGenerateToken)
	}
	return token, nil

}
