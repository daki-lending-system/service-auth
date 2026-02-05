package service

import (
	"service-auth/internal/domain"
	"service-auth/internal/repository"
	"service-auth/pkg/utils"
)

type UserService struct {
	Repo repository.UserRepository
}

func (s *UserService) Register(email, password, nickname string) (*domain.User, error) {
	hashed, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        email,
		Nickname:     nickname,
		PasswordHash: hashed,
	}

	err = s.Repo.CreateUser(user)

	return user, nil
}
