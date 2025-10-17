package services

import (
	"go-ddd/models"
	"go-ddd/repositories"
)

type UserService struct {
	userRepo *repositories.UserRepository
}

func NewUserService(userRepo *repositories.UserRepository) *UserService {

	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) RegisterUserService(email, password string) (models.User, error) {

	s.userRepo.RegisterUser(email, password)

	return models.User{}, nil
}
