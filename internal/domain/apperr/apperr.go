package apperr

import (
	"errors"
	"net/http"

	"github.com/cps/cvforge/internal/response"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Cause }

func New(status int, code string, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Wrap(status int, code string, message string, cause error) *Error {
	return &Error{Status: status, Code: code, Message: message, Cause: cause}
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, response.CodeUnauthorized, message)
}

func Forbidden(message string) *Error {
	return New(http.StatusForbidden, response.CodeForbidden, message)
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, response.CodeNotFound, message)
}

func Conflict(message string) *Error {
	return New(http.StatusConflict, response.CodeConflict, message)
}

func RateLimited(message string) *Error {
	return New(http.StatusTooManyRequests, response.CodeRateLimited, message)
}

func Internal(cause error) *Error {
	return Wrap(http.StatusInternalServerError, response.CodeInternalServerError, "Internal server error", cause)
}

func ToHTTP(err error) (int, string, string) {
	var app *Error
	if errors.As(err, &app) {
		return app.Status, app.Code, app.Message
	}
	return http.StatusInternalServerError, response.CodeInternalServerError, "Internal server error"
}
