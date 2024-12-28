package exception

import "errors"

var ErrInvalidRequest = errors.New("VALIDATION_EXCEPTION")
var ErrNotFound = errors.New("NOT_FOUND_EXCEPTION")
var ErrInternalServer = errors.New("INTERNAL_SERVER_ERROR_EXCEPTION")
var ErrUnauthorized = errors.New("UNAUTHORIZED_EXCEPTION")
var ErrForbidden = errors.New("FORBIDDEN_EXCEPTION")

type Exception struct {
	Message           string `json:"message"`
	Status            int    `json:"status"`
	Type              error  `json:"type"`
	detailsIncludeded bool
}

func (e *Exception) Error() string {
	if e.detailsIncludeded {
		return e.Message + " " + e.Type.Error()
	}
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

func (e *Exception) IncludeDetails() *Exception {
	e.detailsIncludeded = true
	return e
}

var InternalServerError = func(message string) *Exception {
	return WithMessage(message).WithStatus(500).WithType(ErrInternalServer)
}
