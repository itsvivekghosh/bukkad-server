package util

import (
	"context"
	"errors"
	"net/http"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// UnauthorizedException is returned when authentication or authorization fails.
type UnauthorizedException struct {
	Message string
}

func (e *UnauthorizedException) Error() string {
	return e.Message
}

// TokenPrincipal represents the authenticated principal extracted from a JWT.
type TokenPrincipal struct {
	UserID   int64
	Email    string
	Name     string
	Role     string
	Active   bool
}

// SecurityUtils provides security utility functions for extracting the current
// authenticated user from the security context.
type SecurityUtils struct {
	customerRepository repository.CustomerRepository
}

// NewSecurityUtils creates a new SecurityUtils.
func NewSecurityUtils(customerRepository repository.CustomerRepository) *SecurityUtils {
	return &SecurityUtils{customerRepository: customerRepository}
}

// GetCurrentUser returns the currently authenticated customer.
func (s *SecurityUtils) GetCurrentUser(ctx context.Context) (*entity.Customer, error) {
	principal := s.getCurrentPrincipal()
	return s.customerRepository.FindByID(ctx, principal.UserID)
}

// GetCurrentUserID returns the ID of the currently authenticated user.
func (s *SecurityUtils) GetCurrentUserID(ctx context.Context) (int64, error) {
	principal := s.getCurrentPrincipal()
	return principal.UserID, nil
}

// GetCurrentUserEmail returns the email of the currently authenticated user.
func (s *SecurityUtils) GetCurrentUserEmail(ctx context.Context) (string, error) {
	principal := s.getCurrentPrincipal()
	return principal.Email, nil
}

// GetCurrentUserPhoneNumber returns the phone number of the current user.
func (s *SecurityUtils) GetCurrentUserPhoneNumber(ctx context.Context) (string, error) {
	customer, err := s.GetCurrentUser(ctx)
	if err != nil {
		return "", err
	}
	return customer.PhoneNumber, nil
}

// IsCurrentUser checks if the given user ID matches the current user.
func (s *SecurityUtils) IsCurrentUser(ctx context.Context, userID int64) bool {
	currentID, err := s.GetCurrentUserID(ctx)
	if err != nil {
		return false
	}
	return currentID == userID
}

// getCurrentPrincipal extracts the current authenticated principal from the
// security context. Returns a zero-value principal if not authenticated.
func (s *SecurityUtils) getCurrentPrincipal() *TokenPrincipal {
	// In a real implementation, this would extract from the security context.
	// For now, return a zero-value principal which will cause callers
	// to handle the absence (UserID will be 0).
	return &TokenPrincipal{}
}

var _ = errors.New
var _ = http.StatusOK
