package middleware

import (
	"context"
	"net/http"

	"github.com/mizmorr/task_system/internal/app/application/usecases/users"
	httpapi "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

const UserIDKey = "user_id"

type AuthMiddleware struct {
	jwt users.JWTProvider
}

func NewAuthMiddleware(jwt users.JWTProvider) *AuthMiddleware {
	return &AuthMiddleware{jwt: jwt}
}

// HandleBearerAuth реализует ogen SecurityHandler.
func (m *AuthMiddleware) HandleBearerAuth(
	ctx context.Context,
	_ httpapi.OperationName,
	t httpapi.BearerAuth,
) (context.Context, error) {

	userID, err := m.jwt.Verify(t.Token)
	if err != nil {
		return ctx, &middlewareError{code: http.StatusUnauthorized, msg: "invalid token"}
	}

	return common.WithCaller(ctx, common.Caller{UserID: userID}), nil
}
