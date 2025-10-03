package services

import (
	"errors"
	"myapp/internal/auth"
	"myapp/internal/models"
	"myapp/internal/security"
)

type AuthService struct {
	userService *UserService
}

func NewAuthService(userService *UserService) *AuthService {
	return &AuthService{userService: userService}
}

func (s *AuthService) Register(
	newUser models.UserCreate) (accessToken string, refreshToken string, err error) {

	id, err := s.userService.CreateUser(newUser)
	if err != nil {
		return "", "", err
	}

	accessToken, err = auth.GenerateAccessToken(id)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = auth.GenerateRefreshToken(id)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) Login(
	userData models.UserLogin) (accessToken string, refreshToken string, err error) {

	user, err := s.userService.repo.GetbyName(userData.Username)
	if err != nil {
		return "", "", err
	}

	if err = security.VerifyPasswordBcrypt([]byte(user.HashedPassword), userData.Password); err != nil {
		return "", "", errors.New("invalid password")
	}

	accessToken, err = auth.GenerateAccessToken(user.Id)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = auth.GenerateRefreshToken(user.Id)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) Me(id int) (models.UserResponse, error) {
	user, err := s.userService.GetUser(id)
	if err != nil {
		return models.UserResponse{}, err
	}

	return user, nil
}
