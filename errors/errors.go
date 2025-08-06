package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// Error error
type Error struct {
	Code       Code   `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e Error) Error() string {
	return fmt.Sprintf("code:%d message:%v", e.Code, e.Message)
}

// Msg msg
func (e *Error) Msg(msg string) *Error {
	tmp := *e
	tmp.Message = msg
	return &tmp
}

// IsCode ...
func IsCode(err error, codes ...Code) bool {
	switch e := err.(type) {
	case Error:
		for _, v := range codes {
			if v == e.Code {
				return true
			}
		}
	case *Error:
		for _, v := range codes {
			if v == e.Code {
				return true
			}
		}
	}
	return false
}

// NewHTTPErr ...
// status default 200
func NewHTTPErr(code Code, msg string, status ...int) *Error {
	st := 200
	if len(status) > 0 {
		st = status[0]
	}
	return &Error{
		Code:       code,
		Message:    msg,
		HTTPStatus: st,
	}
}

// NewHTTPBadRequest 400
func NewHTTPBadRequest(msg ...string) *Error {
	str := "请求参数解析失败"
	if len(msg) > 0 {
		str = msg[0]
	}
	return &Error{
		Code:       http.StatusBadRequest,
		Message:    str,
		HTTPStatus: http.StatusBadRequest,
	}
}

// NewCode ...
func NewCode(code Code) *Error {
	return newErrorCode(code, "")
}

// NewErrCode ...
func NewErrCode(code Code, msg string) *Error {
	return newErrorCode(code, msg)
}

func newErrorCode(code Code, msg string) *Error {
	return &Error{Code: code, Message: msg}
}

// As errors.As
func As(err error, target any) bool {
	return errors.As(err, target)
}

// Is errors.Is
func Is(err error, target error) bool {
	return errors.Is(err, target)
}

// Join errors.Join
func Join(errs ...error) error {
	return errors.Join(errs...)
}

// New Msg = text, Code = Err
func New(text string) error {
	return &Error{Code: ErrInternalServer, Message: text}
}

// Unwrap errors.Unwrap
func Unwrap(err error) error {
	return errors.Unwrap(err)
}
