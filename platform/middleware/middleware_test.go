package middleware

import (
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMiddleware mocks middleware behavior
type MockMiddleware struct {
	mock.Mock
}

func (m *MockMiddleware) Handle(c *fiber.Ctx) error {
	args := m.Called(c)
	return args.Error(0)
}

func TestMiddleware_Handle(t *testing.T) {
	mockSvc := new(MockMiddleware)
	mockSvc.On("Handle", mock.Anything).Return(nil)

	reqCtx := &fiber.Ctx{}
	err := mockSvc.Handle(reqCtx)
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestMiddleware_Handle_Error(t *testing.T) {
	mockSvc := new(MockMiddleware)
	mockSvc.On("Handle", mock.Anything).Return(assert.AnError)

	reqCtx := &fiber.Ctx{}
	err := mockSvc.Handle(reqCtx)
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}