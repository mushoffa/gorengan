package server

import (
	"errors"
	"fmt"
)

var (
	errMutualNeedsTLS = errors.New("server: WithMutualTLS requires WithTLS")
)

type Error struct {
	Code    int
	Message string
}

func NewError(code int, message string) *Error {
	return &Error{Code: code, Message: message}
}

func (e *Error) Error() string {
	return fmt.Sprintf("http %d: %s", e.Code, e.Message)
}
