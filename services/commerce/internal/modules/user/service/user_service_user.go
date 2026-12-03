package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser creates a new user.
func (s *userServiceImpl) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Check if email exists
	exists, err := s.repo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to check email existence")
	}
	if exists {
		return nil, exception.New(exception.ErrCodeEmailExists, "email already exists")
	}

	// Check if phone exists
	if req.Phone != "" {
		exists, err = s.repo.ExistsByPhone(ctx, req.Phone)
		if err != nil {
			return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to check phone existence")
		}
		if exists {
			return nil, exception.New(exception.ErrCodePhoneExists, "phone already exists")
		}
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to hash password")
	}

	// Create user entity
	user := req.ToUserEntity(string(passwordHash))
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create user")
	}

	s.logger.Info(ctx, "user_created", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})

	return dto.ToUserResponse(user), nil
}

// GetUser retrieves a user by ID.
func (s *userServiceImpl) GetUser(ctx context.Context, id uint64) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeUserNotFound, "user not found")
	}
	return dto.ToUserResponse(user), nil
}

// GetUserByEmail retrieves a user by email.
func (s *userServiceImpl) GetUserByEmail(ctx context.Context, email string) (*dto.UserResponse, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user by email")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeUserNotFound, "user not found")
	}
	return dto.ToUserResponse(user), nil
}