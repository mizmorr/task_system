package middleware

import "fmt"

// middlewareError реализует ogenerrors.Error — DefaultErrorHandler возьмёт Code() как HTTP-статус.
type middlewareError struct {
	code int
	msg  string
}

func (e *middlewareError) OperationName() string { return "" }
func (e *middlewareError) OperationID() string   { return "" }
func (e *middlewareError) Code() int             { return e.code }
func (e *middlewareError) Unwrap() error         { return nil }
func (e *middlewareError) FormatError(p interface{ Printf(string, ...interface{}) }) error {
	return nil
}
func (e *middlewareError) Error() string { return e.msg }
func (e *middlewareError) Format(s fmt.State, verb rune) {
	_, _ = fmt.Fprint(s, e.msg)
}
