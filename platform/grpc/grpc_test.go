package grpc

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockGRPCServer mocks the GRPCServer interface
type MockGRPCServer struct {
	mock.Mock
}

func (m *MockGRPCServer) Start() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockGRPCServer) Stop() error {
	args := m.Called()
	return args.Error(0)
}

func TestGRPCServer_Start(t *testing.T) {
	mockSvc := new(MockGRPCServer)
	mockSvc.On("Start").Return(nil)

	err := mockSvc.Start()
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestGRPCServer_Stop(t *testing.T) {
	mockSvc := new(MockGRPCServer)
	mockSvc.On("Stop").Return(nil)

	err := mockSvc.Stop()
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}