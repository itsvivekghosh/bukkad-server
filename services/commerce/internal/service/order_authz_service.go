package service

import (
	"context"
	"errors"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/platform/authz"
)

// ============================================================================
// ORDER AUTHORIZATION SERVICE
// ============================================================================

// OrderAuthzService handles order authorization checks.
type OrderAuthzService struct {
	orderRepo OrderRepository
	authorizer *authz.Authorizer
}

// OrderRepository is a minimal interface for order authorization.
type OrderRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.Order, error)
}

// NewOrderAuthzService creates a new OrderAuthzService.
func NewOrderAuthzService(orderRepo OrderRepository, authorizer *authz.Authorizer) *OrderAuthzService {
	return &OrderAuthzService{orderRepo: orderRepo, authorizer: authorizer}
}

// CanAccessOrder checks if a principal can access an order.
func (s *OrderAuthzService) CanAccessOrder(ctx context.Context, principal *authz.Principal, orderID int64) error {
	if _, err := s.orderRepo.FindByID(ctx, orderID); err != nil {
		return errors.New("order not found")
	}

	// Check role-based authorization
	result, err := s.authorizer.AuthorizeSimple(ctx, principal, authz.ResourceOrder, authz.ActionRead)
	if err != nil || !result.Allowed {
		return errors.New("unauthorized to access order")
	}
	return nil
}

// CanManageOrder checks if a principal can manage an order (cancel, update status).
func (s *OrderAuthzService) CanManageOrder(ctx context.Context, principal *authz.Principal, orderID int64) error {
	if _, err := s.orderRepo.FindByID(ctx, orderID); err != nil {
		return errors.New("order not found")
	}

	// Check role-based authorization
	result, err := s.authorizer.AuthorizeSimple(ctx, principal, authz.ResourceOrder, authz.ActionManage)
	if err != nil || !result.Allowed {
		return errors.New("unauthorized to manage order")
	}
	return nil
}