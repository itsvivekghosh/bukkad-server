package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
)

type CustomUserDetailsService struct {
	userRepo *repository.UserRepository
}

func NewCustomUserDetailsService(userRepo *repository.UserRepository) *CustomUserDetailsService {
	return &CustomUserDetailsService{
		userRepo: userRepo,
	}
}

func (s *CustomUserDetailsService) LoadUserByUsername(ctx context.Context, email string) (*model.UserDetails, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, model.ErrUserNotFound
	}

	return &model.UserDetails{
		User: user,
	}, nil
}

func (s *CustomUserDetailsService) LoadUserByID(ctx context.Context, userID uuid.UUID) (*model.UserDetails, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID.String())
	if err != nil {
		return nil, model.ErrUserNotFound
	}

	return &model.UserDetails{
		User: user,
	}, nil
}
