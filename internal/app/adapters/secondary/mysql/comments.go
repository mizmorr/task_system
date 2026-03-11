package mysql

import (
	"context"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	"github.com/mizmorr/task_system/internal/app/application/usecases/comments"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
	"github.com/mizmorr/task_system/internal/pkg/sqlit"
)

func (d *Database) GetCommentsConnection(ctx context.Context) (comments.Connection, error) {
	return d.conn.getConnection(ctx)
}

func (c *connector) CreateComment(ctx context.Context, comment *domain.TaskComment) error {
	if err := c.queries().CreateComment(ctx, converters.TaskCommentToCreateParams(comment)); err != nil {
		return c.commentErrorMapper(err)
	}
	return nil
}

func (c *connector) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.TaskComment, error) {
	row, err := c.queries().GetCommentByID(ctx, id.String())
	if err != nil {
		return nil, c.commentErrorMapper(err)
	}
	comment, err := converters.TaskCommentFromGen(row)
	if err != nil {
		return nil, c.commentErrorMapper(err)
	}
	return comment, nil
}

func (c *connector) UpdateComment(ctx context.Context, comment *domain.TaskComment) error {
	rowsAffected, err := c.queries().UpdateComment(ctx, converters.TaskCommentToUpdateParams(comment))
	if err != nil {
		return c.commentErrorMapper(err)
	}

	if rowsAffected == 0 {
		return domainerrors.New(domainerrors.CodeForbidden, "comment not found or not owned by user")
	}
	return nil
}

func (c *connector) DeleteComment(ctx context.Context, id, userID uuid.UUID) error {
	rowsAffected, err := c.queries().DeleteComment(ctx, gen.DeleteCommentParams{
		ID:     id.String(),
		UserID: userID.String(),
	})
	if err != nil {
		return c.commentErrorMapper(err)
	}
	if rowsAffected == 0 {
		return domainerrors.New(domainerrors.CodeForbidden, "comment not found or not owned by user")
	}
	return nil
}

func (c *connector) ListComments(
	ctx context.Context,
	taskID uuid.UUID,
	f filters.CommentsFilters,
) (common.Paginated[[]*domain.TaskComment], error) {
	var dummy common.Paginated[[]*domain.TaskComment]

	total, err := c.queries().CountCommentsByTask(ctx, taskID.String())
	if err != nil {
		return dummy, c.commentErrorMapper(err)
	}
	if total == 0 {
		return dummy, domainerrors.New(domainerrors.CodeNotFound, "comments not found")
	}

	genRows, err := c.queries().ListCommentsByTask(ctx, gen.ListCommentsByTaskParams{
		TaskID: taskID.String(),
		Limit:  f.Limit,
		Offset: f.Offset,
	})
	if err != nil {
		return dummy, c.commentErrorMapper(err)
	}

	result, err := sqlit.Collect(sqlit.Slice(genRows, converters.TaskCommentFromGenRow))
	if err != nil {
		return dummy, c.commentErrorMapper(err)
	}

	return common.NewPaginated(result, total, f.Limit, f.Offset), nil
}

func (c *connector) commentErrorMapper(err error) error {
	return fromSQL(err, "task_comment", c.log)
}
