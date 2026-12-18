package testutil

import (
	"github.com/stretchr/testify/mock"
)

// MockRepository provides a generic mock repository pattern
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) On(methodName string, args ...interface{}) *mock.Call {
	return m.Mock.On(methodName, args...)
}

func (m *MockRepository) AssertExpectations(t mock.TestingT) bool {
	return m.Mock.AssertExpectations(t)
}

// MockService provides a generic mock service pattern
type MockService struct {
	mock.Mock
}

func (m *MockService) On(methodName string, args ...interface{}) *mock.Call {
	return m.Mock.On(methodName, args...)
}

func (m *MockService) AssertExpectations(t mock.TestingT) bool {
	return m.Mock.AssertExpectations(t)
}

// AnyContext matches any context.Context
var AnyContext = mock.AnythingOfType("*context.context")

// AnyUUID matches any UUID string
func AnyUUID() interface{} {
	return mock.AnythingOfType("string")
}

// AnyError matches any error
var AnyError = mock.AnythingOfType("*errors.errorString")

// SetupMockRepository sets up common repository mock expectations
func SetupMockRepository(m *MockRepository) {
	m.On("Close").Return(nil).Maybe()
}

// AssertMockRepository asserts all expectations on mock repository
func AssertMockRepository(t mock.TestingT, m *MockRepository) {
	m.AssertExpectations(t)
}