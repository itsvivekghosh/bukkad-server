package service

import (
	"github.com/bhukkad/commerce/internal/modules/user/repository"
	"github.com/bhukkad/commerce/pkg/logger"
)

// userServiceImpl implements UserService.
type userServiceImpl struct {
	repo   repository.UserRepository
	logger *logger.Logger
}

// NewUserService creates a new UserService.
func NewUserService(repo repository.UserRepository, log *logger.Logger) UserService {
	return &userServiceImpl{repo: repo, logger: log}
}