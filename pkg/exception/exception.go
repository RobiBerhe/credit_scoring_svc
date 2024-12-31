package exception

import (
	"errors"
	"strings"
)

var ErrInvalidRequest = errors.New("VALIDATION_EXCEPTION")
var ErrNotFound = errors.New("NOT_FOUND_EXCEPTION")
var ErrInternalServer = errors.New("INTERNAL_SERVER_ERROR")
var ErrUnauthorized = errors.New("UNAUTHORIZED_EXCEPTION")
var ErrForbidden = errors.New("FORBIDDEN_EXCEPTION")

type Exception struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Detail  error  `json:"detail"`
	Type    error  `json:"type"` //one of the predefined errors
}

func (e *Exception) Error() string {
	return e.Message
}

func WithMessage(message string) *Exception {
	return &Exception{
		Message: message,
	}
}

func WithStatus(status int) *Exception {
	return &Exception{
		Status: status,
	}
}

func WithDetail(t error) *Exception {
	return &Exception{
		Detail: t,
	}
}

func WithType(t error) *Exception {
	return &Exception{
		Type: t,
	}
}

func (e *Exception) WithMessage(message string) *Exception {
	e.Message = message
	return e
}

func (e *Exception) WithStatus(status int) *Exception {
	e.Status = status
	return e
}

func (e *Exception) WithDetail(t error) *Exception {
	e.Detail = t
	return e
}

func (e *Exception) WithType(t error) *Exception {
	e.Type = t
	return e
}

var InternalServerError = func(message string, err error) *Exception {
	return WithMessage(message).WithStatus(500).WithDetail(err).WithType(ErrInternalServer)
}

var ValidationError = func(errs []string) *Exception {
	return WithMessage(strings.Join(errs, ",")).WithStatus(400).WithType(ErrInvalidRequest)
}

var InvalidRequest = func(message string) *Exception {
	return WithMessage(message).WithStatus(400).WithType(ErrInvalidRequest)
}

var NotFoundError = func(message string) *Exception {
	return WithMessage(message).WithStatus(404).WithType(ErrNotFound)
}
