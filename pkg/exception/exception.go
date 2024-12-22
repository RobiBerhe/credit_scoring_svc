package exception

import "errors"

var ValidationException = errors.New("VALIDATION_EXCEPTION")
var NotFoundException = errors.New("NOT_FOUND_EXCEPTION")
var InternalServerErrorException = errors.New("INTERNAL_SERVER_ERROR_EXCEPTION")
var UnauthorizedException = errors.New("UNAUTHORIZED_EXCEPTION")
var ForbiddenException = errors.New("FORBIDDEN_EXCEPTION")

type Exception struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Type    error  `json:"type"`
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

func (e *Exception) WithType(t error) *Exception {
	e.Type = t
	return e
}
