package exception

import (
	"fmt"
	"runtime"
)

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
	return int(e.Code.HTTPStatus())
}

func (e *AppException) WithContext(traceID, requestID, operation string) *AppException {
	e.TraceID = traceID; e.RequestID = requestID; e.Operation = operation; return e
}

func New(code ErrorCode, msg string) *AppException {
	return &AppException{Code: code, Message: msg, File: callerFile(), Line: callerLine()}
}

func callerFile() string { _, file, _, ok := runtime.Caller(2); if !ok { return "unknown" }; for i := len(file) - 1; i >= 0; i-- { if file[i] == '/' { return file[i+1:] } }; return file }
func callerLine() int { _, _, line, ok := runtime.Caller(2); if !ok { return 0 }; return line }

// WithCause sets the cause.
func (e *AppException) WithCause(cause error) *AppException {
	e.Cause = cause
	return e
}

// WithDetails sets details.
func (e *AppException) WithDetails(details map[string]interface{}) *AppException {
	e.Details = details
	return e
}
