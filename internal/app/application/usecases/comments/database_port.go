package comments

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type Database interface {
	GetCommentsConnection(ctx context.Context) (Connection, error)
}

type Connection interface {
	GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.TaskComment, error)
	CreateComment(ctx context.Context, comment *domain.TaskComment) error
	UpdateComment(ctx context.Context, comment *domain.TaskComment) error
	DeleteComment(ctx context.Context, commentID, userID uuid.UUID) error
	ListComments(ctx context.Context, taskID uuid.UUID, f filters.CommentsFilters) (common.Paginated[[]*domain.TaskComment], error)

	Close()
}
