package errors

import "fmt"

type DomainError struct {
	code    Code
	message string
	cause   error // оборачиваемая ошибка (опционально)
}

func New(code Code, message string) *DomainError {
	return &DomainError{code: code, message: message, cause: nil}
}

func Wrap(code Code, message string, cause error) *DomainError {
	return &DomainError{code: code, message: message, cause: cause}
}

func (e *DomainError) Code() Code      { return e.code }
func (e *DomainError) Message() string { return e.message }
func (e *DomainError) Cause() error    { return e.cause }

func (e *DomainError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.code, e.message, e.cause)
	}
	return fmt.Sprintf("[%s] %s", e.code, e.message)
}

func (e *DomainError) Unwrap() error { return e.cause }

// Is — позволяет сравнивать по коду через errors.Is
func (e *DomainError) Is(target error) bool {
	if t, ok := target.(*DomainError); ok {
		return e.code == t.code
	}

	return false
}
