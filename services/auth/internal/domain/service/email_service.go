package service

import (
	"context"
)

// EmailService defines the interface for sending emails
type EmailService interface {
	SendVerificationEmail(ctx context.Context, email, userID string) error
	SendPasswordResetEmail(ctx context.Context, email, token string) error
	SendWelcomeEmail(ctx context.Context, email, name string) error
	SendMFAEnabledEmail(ctx context.Context, email string) error
	SendMFADisabledEmail(ctx context.Context, email string) error
}