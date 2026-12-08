package exception

import (
	"errors"
	"fmt"
	"runtime"
)

type ErrorCode string

const (
	ErrCodeBadRequest     ErrorCode = "BAD_REQUEST"
	ErrCodeValidation     ErrorCode = "VALIDATION_ERROR"
	ErrCodeNotFound       ErrorCode = "RESOURCE_NOT_FOUND"
	ErrCodeConflict       ErrorCode = "RESOURCE_CONFLICT"
	ErrCodeUnauthorized   ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden      ErrorCode = "FORBIDDEN"
	ErrCodeInternal       ErrorCode = "INTERNAL_ERROR"
	ErrCodeDatabase       ErrorCode = "DATABASE_ERROR"
	ErrCodeExternal       ErrorCode = "EXTERNAL_SERVICE_ERROR"
)

func (c ErrorCode) HTTPStatus() int {
	switch c {
	case ErrCodeBadRequest: return 400
	case ErrCodeValidation: return 400
	case ErrCodeNotFound: return 404
	case ErrCodeConflict: return 409
	case ErrCodeUnauthorized: return 401
	case ErrCodeForbidden: return 403
	case ErrCodeDatabase: return 500
	case ErrCodeExternal: return 502
	default: return 500
	}
}

type AppException struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	StatusCode int                    `json:"-"`
	Cause      error                  `json:"-"`
	File       string                 `json:"-"`
	Line       int                    `json:"-"`
	TraceID    string                 `json:"trace_id,omitempty"`
	RequestID  string                 `json:"request_id,omitempty"`
	Operation  string                 `json:"operation,omitempty"`
}

func (e *AppException) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppException) Unwrap() error { return e.Cause }

func (e *AppException) HTTPStatus() int {
	if e.StatusCode > 0 { return e.StatusCode }
	return e.Code.HTTPStatus()
}

func (e *AppException) WithDetails(details map[string]interface{}) *AppException { e.Details = details; return e }
func (e *AppException) WithCause(cause error) *AppException { e.Cause = cause; return e }
func (e *AppException) WithContext(traceID, requestID, operation string) *AppException { e.TraceID = traceID; e.RequestID = requestID; e.Operation = operation; return e }

var ErrNoRows = errors.New("sql: no rows in result set")

func callerInfo(skip int) (string, int) {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok { return "unknown", 0 }
	for i := len(file) - 1; i >= 0; i-- { if file[i] == '/' { file = file[i+1:]; break } }
	_ = pc
	return file, line
}

func newWithLocation(code ErrorCode, msg string, cause error, skip int) *AppException {
	file, line := callerInfo(skip)
	return &AppException{Code: code, Message: msg, Cause: cause, File: file, Line: line}
}

func New(code ErrorCode, msg string) *AppException { return newWithLocation(code, msg, nil, 2) }
func NewWithCause(code ErrorCode, msg string, cause error) *AppException { return newWithLocation(code, msg, cause, 2) }

func BadRequest(msg string, cause error) *AppException { return NewWithCause(ErrCodeBadRequest, msg, cause) }
func Validation(msg string, details any) *AppException {
	e := New(ErrCodeValidation, msg)
	if details != nil { if m, ok := details.(map[string]interface{}); ok { e.Details = m } }
	return e
}
func NotFound(msg string) *AppException { return New(ErrCodeNotFound, msg) }
func Conflict(msg string) *AppException { return New(ErrCodeConflict, msg) }
func Unauthorized(msg string) *AppException { return New(ErrCodeUnauthorized, msg) }
func Forbidden(msg string) *AppException { return New(ErrCodeForbidden, msg) }
func Internal(msg string, cause error) *AppException { return NewWithCause(ErrCodeInternal, msg, cause) }
func Database(msg string, cause error) *AppException { return NewWithCause(ErrCodeDatabase, msg, cause) }

func NormalizeError(err error) *AppException {
	if err == nil { return nil }
	var appErr *AppException
	if errors.As(err, &appErr) { return appErr }
	if errors.Is(err, ErrNoRows) { return NotFound("resource not found") }
	return Internal("internal error", err)
}
