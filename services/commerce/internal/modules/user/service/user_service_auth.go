package service

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"golang.org/x/crypto/bcrypt"
)

// Login authenticates a user.
func (s *userServiceImpl) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeInvalidCredentials, "invalid credentials")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, exception.New(exception.ErrCodeInvalidCredentials, "invalid credentials")
	}

	if !user.IsActive {
		return nil, exception.New(exception.ErrCodeForbidden, "account is deactivated")
	}

	// TODO: Generate JWT tokens
	// For now, return placeholder tokens
	accessToken := "access_token_placeholder"
	refreshToken := "refresh_token_placeholder"

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	s.repo.Update(ctx, user)

	return &dto.LoginResponse{
		User:         *dto.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    3600,
	}, nil
}

// RefreshToken refreshes access token.
func (s *userServiceImpl) RefreshToken(ctx context.Context, refreshToken string) (*dto.TokenResponse, error) {
	// TODO: Validate refresh token and generate new access token
	return &dto.TokenResponse{
		AccessToken:  "new_access_token",
		RefreshToken: "new_refresh_token",
		ExpiresIn:    3600,
	}, nil
}

// ChangePassword changes user password.
func (s *userServiceImpl) ChangePassword(ctx context.Context, userID uint64, req *dto.ChangePasswordRequest) error {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return exception.New(exception.ErrCodeInvalidCredentials, "current password is incorrect")
	}

	// Hash new password
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to hash password")
	}

	user.PasswordHash = string(newHash)
	if err := s.repo.Update(ctx, user); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to update password")
	}

	return nil
}

// VerifyEmail verifies user email.
func (s *userServiceImpl) VerifyEmail(ctx context.Context, userID uint64) error {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	user.IsVerified = true
	return s.repo.Update(ctx, user)
}

// RequestPasswordReset requests password reset.
func (s *userServiceImpl) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		// Don't reveal if email exists
		return nil
	}

	// TODO: Send password reset email
	return nil
}

// ResetPassword resets user password.
func (s *userServiceImpl) ResetPassword(ctx context.Context, token, newPassword string) error {
	// TODO: Validate reset token and get user ID
	// For now, return not implemented
	return errors.New("not implemented")
}