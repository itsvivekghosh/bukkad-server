package service

import (
	"context"
	"fmt"
)

// NoopEmailService is a no-op implementation of EmailService for development
type NoopEmailService struct{}

func NewNoopEmailService() *NoopEmailService {
	return &NoopEmailService{}
}

func (n *NoopEmailService) SendVerificationEmail(ctx context.Context, email, userID string) error {
	fmt.Printf("[EMAIL] Would send verification email to %s (userID: %s)\n", email, userID)
	return nil
}

func (n *NoopEmailService) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	fmt.Printf("[EMAIL] Would send password reset email to %s (token: %s)\n", email, token)
	return nil
}

func (n *NoopEmailService) SendWelcomeEmail(ctx context.Context, email, name string) error {
	fmt.Printf("[EMAIL] Would send welcome email to %s (%s)\n", email, name)
	return nil
}

func (n *NoopEmailService) SendMFAEnabledEmail(ctx context.Context, email string) error {
	fmt.Printf("[EMAIL] Would send MFA enabled email to %s\n", email)
	return nil
}

func (n *NoopEmailService) SendMFADisabledEmail(ctx context.Context, email string) error {
	fmt.Printf("[EMAIL] Would send MFA disabled email to %s\n", email)
	return nil
}
