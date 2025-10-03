package services

import (
	"myapp/internal/models"
	"myapp/internal/repository"
	"myapp/internal/security"
)


type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUser(id int) (models.UserResponse, error) {
	user, err := s.repo.GetById(id)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		Id:       user.Id,
		Username: user.Username,
	}, nil
}

func (s *UserService) GetAllUsers() ([]models.UserResponse, error) {
	users, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var userResponses []models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, models.UserResponse{
			Id:       user.Id,
			Username: user.Username,
		})
	}

	return userResponses, nil
}

func (s *UserService) CreateUser(user models.UserCreate) (int, error) {
	hashedPassword, err := security.HashPasswordBcrypt(user.Password)
	if err != nil {
		return 0, err
	}
	user.Password = string(hashedPassword)
	return s.repo.Create(user)
}

func (s *UserService) UpdateUser(id int, updates models.UserUpdate) (error) {
	if updates.Password != nil {
		hashedPassword, err := security.HashPasswordBcrypt(*updates.Password)
		if err != nil {
			return err
		}
		strHashedPassword := string(hashedPassword)
		updates.Password = &strHashedPassword
	}
	return s.repo.Update(id, updates)
}


func (s *UserService) DeleteUser(id int) (error) {
	return s.repo.Delete(id)
}
