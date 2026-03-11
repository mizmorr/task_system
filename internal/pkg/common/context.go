package common

import (
	"context"

	"github.com/google/uuid"
)

type Caller struct {
	UserID uuid.UUID
}

type callerKey struct{}

// WithCaller сохраняет Caller в контексте.
func WithCaller(ctx context.Context, c Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, c)
}

// GetCaller возвращает Caller из контекста (ok == false, если не установлен).
func GetCaller(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(callerKey{}).(Caller)
	return c, ok
}
