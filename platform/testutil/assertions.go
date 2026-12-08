package testutil

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AssertNoError asserts that err is nil
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.NoError(t, err, msgAndArgs...)
}

// AssertError asserts that err is not nil
func AssertError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.Error(t, err, msgAndArgs...)
}

// AssertErrorIs asserts that err wraps target
func AssertErrorIs(t *testing.T, err, target error, msgAndArgs ...interface{}) {
	require.ErrorIs(t, err, target, msgAndArgs...)
}

// AssertErrorAs asserts that err can be assigned to target
func AssertErrorAs(t *testing.T, err error, target interface{}, msgAndArgs ...interface{}) {
	require.ErrorAs(t, err, target, msgAndArgs...)
}

// AssertEqual asserts that two objects are equal
func AssertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertNotEqual asserts that two objects are not equal
func AssertNotEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	assert.NotEqual(t, expected, actual, msgAndArgs...)
}

// AssertTrue asserts that the value is true
func AssertTrue(t *testing.T, value bool, msgAndArgs ...interface{}) {
	assert.True(t, value, msgAndArgs...)
}

// AssertFalse asserts that the value is false
func AssertFalse(t *testing.T, value bool, msgAndArgs ...interface{}) {
	assert.False(t, value, msgAndArgs...)
}

// AssertNil asserts that the object is nil
func AssertNil(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	assert.Nil(t, object, msgAndArgs...)
}

// AssertNotNil asserts that the object is not nil
func AssertNotNil(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	assert.NotNil(t, object, msgAndArgs...)
}

// AssertContains asserts that the string/array/map contains the substring/element/key
func AssertContains(t *testing.T, s, contains interface{}, msgAndArgs ...interface{}) {
	assert.Contains(t, s, contains, msgAndArgs...)
}

// AssertNotContains asserts that the string/array/map does not contain the substring/element/key
func AssertNotContains(t *testing.T, s, contains interface{}, msgAndArgs ...interface{}) {
	assert.NotContains(t, s, contains, msgAndArgs...)
}

// AssertLen asserts that the object has the specified length
func AssertLen(t *testing.T, object interface{}, length int, msgAndArgs ...interface{}) {
	assert.Len(t, object, length, msgAndArgs...)
}

// AssertGreater asserts that the first value is greater than the second
func AssertGreater(t *testing.T, e1, e2 interface{}, msgAndArgs ...interface{}) {
	assert.Greater(t, e1, e2, msgAndArgs...)
}

// AssertLess asserts that the first value is less than the second
func AssertLess(t *testing.T, e1, e2 interface{}, msgAndArgs ...interface{}) {
	assert.Less(t, e1, e2, msgAndArgs...)
}

// AssertWithinDuration asserts that the two times are within delta
func AssertWithinDuration(t *testing.T, expected, actual time.Time, delta time.Duration, msgAndArgs ...interface{}) {
	assert.WithinDuration(t, expected, actual, delta, msgAndArgs...)
}

// AssertUUIDValid asserts that the string is a valid UUID
func AssertUUIDValid(t *testing.T, s string, msgAndArgs ...interface{}) {
	_, err := uuid.Parse(s)
	require.NoError(t, err, msgAndArgs...)
}

// AssertUUIDEqual asserts that two UUIDs are equal
func AssertUUIDEqual(t *testing.T, expected, actual uuid.UUID, msgAndArgs ...interface{}) {
	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertUUIDNotNil asserts that the UUID is not nil
func AssertUUIDNotNil(t *testing.T, u uuid.UUID, msgAndArgs ...interface{}) {
	assert.NotEqual(t, uuid.Nil, u, msgAndArgs...)
}

// AssertNotEmpty asserts that the object is not empty
func AssertNotEmpty(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	assert.NotEmpty(t, object, msgAndArgs...)
}

// AssertEmpty asserts that the object is empty
func AssertEmpty(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	assert.Empty(t, object, msgAndArgs...)
}

// AssertEventually asserts that the condition becomes true within the timeout
func AssertEventually(t *testing.T, condition func() bool, timeout, tick time.Duration, msgAndArgs ...interface{}) {
	assert.Eventually(t, condition, timeout, tick, msgAndArgs...)
}

// AssertNever asserts that the condition never becomes true within the timeout
func AssertNever(t *testing.T, condition func() bool, timeout, tick time.Duration, msgAndArgs ...interface{}) {
	assert.Never(t, condition, timeout, tick, msgAndArgs...)
}

// RequireNoError requires that err is nil, failing the test immediately
func RequireNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.NoError(t, err, msgAndArgs...)
}

// RequireError requires that err is not nil, failing the test immediately
func RequireError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.Error(t, err, msgAndArgs...)
}

// RequireEqual requires that two objects are equal, failing the test immediately
func RequireEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	require.Equal(t, expected, actual, msgAndArgs...)
}

// RequireNil requires that the object is nil, failing the test immediately
func RequireNil(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	require.Nil(t, object, msgAndArgs...)
}

// RequireNotNil requires that the object is not nil, failing the test immediately
func RequireNotNil(t *testing.T, object interface{}, msgAndArgs ...interface{}) {
	require.NotNil(t, object, msgAndArgs...)
}

// AssertNoErrorf is like AssertNoError but with formatted message
func AssertNoErrorf(t *testing.T, err error, format string, args ...interface{}) {
	require.NoErrorf(t, err, format, args...)
}

// AssertErrorf is like AssertError but with formatted message
func AssertErrorf(t *testing.T, err error, format string, args ...interface{}) {
	require.Errorf(t, err, format, args...)
}

// IsNotFoundError checks if the error is a "not found" type error
func IsNotFoundError(err error) bool {
	var notFoundErr interface{ NotFound() bool }
	return errors.As(err, &notFoundErr) && notFoundErr.NotFound()
}

// IsAlreadyExistsError checks if the error is an "already exists" type error
func IsAlreadyExistsError(err error) bool {
	var alreadyExistsErr interface{ AlreadyExists() bool }
	return errors.As(err, &alreadyExistsErr) && alreadyExistsErr.AlreadyExists()
}

// IsUnauthorizedError checks if the error is an "unauthorized" type error
func IsUnauthorizedError(err error) bool {
	var unauthorizedErr interface{ Unauthorized() bool }
	return errors.As(err, &unauthorizedErr) && unauthorizedErr.Unauthorized()
}

// IsForbiddenError checks if the error is a "forbidden" type error
func IsForbiddenError(err error) bool {
	var forbiddenErr interface{ Forbidden() bool }
	return errors.As(err, &forbiddenErr) && forbiddenErr.Forbidden()
}