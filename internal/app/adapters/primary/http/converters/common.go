package converters

import (
	gen "github.com/mizmorr/task_system/internal/httpapi"
)

// OptToPtr возвращает указатель на значение если оно установлено, иначе nil.
// Работает с любым ogen OptXxx / OptNilXxx типом у которого есть Get().
func OptToPtr[T any, O interface{ Get() (T, bool) }](opt O) *T {
	if v, ok := opt.Get(); ok {
		return &v
	}
	return nil
}

// ConvertToOptString конвертирует строку домена в gen.OptNilString.
// Пустая строка → не установлено.
func ConvertToOptString(x string) gen.OptNilString {
	if x == "" {
		return gen.OptNilString{}
	}
	return gen.NewOptNilString(x)
}

// OptFromPtr конвертирует указатель в O через conv. Nil → zero value O.
func OptFromPtr[T any, O any](p *T, conv func(T) O) O {
	var zero O
	if p == nil {
		return zero
	}
	return conv(*p)
}

// Opt применяет conv к значению v.
func Opt[T any, O any](v T, conv func(T) O) O {
	return conv(v)
}
