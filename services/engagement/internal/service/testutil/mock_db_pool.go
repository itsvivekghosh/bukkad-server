package testutil

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/mock"
)

// MockDBPool for testing DBPoolInterface
type MockDBPool struct {
	mock.Mock
}

func (m *MockDBPool) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return &MockRow{Err: pgx.ErrNoRows}
	}
	return mockArgs.Get(0).(pgx.Row)
}

func (m *MockDBPool) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgx.Rows), mockArgs.Error(1)
}

func (m *MockDBPool) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return pgconn.CommandTag{}, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgconn.CommandTag), mockArgs.Error(1)
}

// MockRow implements pgx.Row for testing
type MockRow struct {
	IntVal    int
	StringVal string
	Err       error
}

func (m *MockRow) Scan(dest ...interface{}) error {
	if m.Err != nil {
		return m.Err
	}
	if len(dest) > 0 {
		if ptr, ok := dest[0].(*int); ok {
			*ptr = m.IntVal
		}
		if ptr, ok := dest[0].(*string); ok {
			*ptr = m.StringVal
		}
	}
	return nil
}