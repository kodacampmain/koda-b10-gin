package apierror

import "errors"

var ErrDuplicate = errors.New("email already used")

type userError struct {
	Code  int
	Error error
}

func NewUserError(code int, err error) userError {
	return userError{
		Code:  code,
		Error: err,
	}
}

type errCode int
type errMsg string

var UserError = map[errMsg]errCode{
	"email already used": 409,
}
