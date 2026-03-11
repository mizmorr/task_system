package users

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type Database interface {
	GetUsersConnection(ctx context.Context) (Connection, error)
}

type Connection interface {
	StartUsersTransaction(ctx context.Context) (Connection, common.Finalizer, error)

	CreateUser(ctx context.Context, user *domain.User) error
	UpdateUser(ctx context.Context, user *domain.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)

	Close()
}
