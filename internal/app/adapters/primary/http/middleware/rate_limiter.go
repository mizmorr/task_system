package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/mizmorr/task_system/internal/pkg/common"
	"github.com/ogen-go/ogen/middleware"
)

type Limiter interface {
	Allow(ctx context.Context, id uuid.UUID) (bool, error)
}

var (
	errRateLimitExceeded  = &middlewareError{code: http.StatusTooManyRequests, msg: "rate limit exceeded"}
	errLimiterUnavailable = &middlewareError{code: http.StatusInternalServerError, msg: "rate limiter unavailable"}
)

func RateLimit(limiter Limiter) middleware.Middleware {
	return func(
		req middleware.Request,
		next func(req middleware.Request) (middleware.Response, error),
	) (middleware.Response, error) {
		// Skip rate limiting for unauthenticated endpoints (register, login)
		caller, ok := common.GetCaller(req.Context)
		if !ok || caller.UserID == uuid.Nil {
			// No caller in context - this is an unauthenticated endpoint, skip rate limiting
			return next(req)
		}

		allowed, err := limiter.Allow(req.Context, caller.UserID)
		if err != nil {
			return middleware.Response{}, errLimiterUnavailable
		}
		if !allowed {
			return middleware.Response{}, errRateLimitExceeded
		}
		return next(req)
	}
}
