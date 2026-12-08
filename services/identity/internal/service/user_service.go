package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.userRepo.ListUsers(context.Background(), offset, limit)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *UserService) VerifyUser(ctx context.Context, id string) error {
	return s.userRepo.VerifyUser(ctx, id)
}

func (s *UserService) ActivateUser(ctx context.Context, id string) error {
	return s.userRepo.ActivateUser(ctx, id)
}

func (s *UserService) DeactivateUser(ctx context.Context, id string) error {
	return s.userRepo.DeactivateUser(ctx, id)
}

func (s *UserService) EraseUser(ctx context.Context, id string) error {
	return s.userRepo.EraseUser(ctx, id)
}