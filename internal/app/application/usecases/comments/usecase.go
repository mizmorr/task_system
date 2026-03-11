package comments

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type UseCase struct {
	db  Database
	log *slog.Logger
}

func NewUseCase(db Database, log *slog.Logger) *UseCase {
	return &UseCase{db: db, log: log}
}

// ── Add ───────────────────────────────────────────────────────

func (uc *UseCase) AddComment(ctx context.Context, caller common.Caller, taskID uuid.UUID, body string) (*domain.TaskComment, error) {
	comment, err := domain.NewTaskComment(taskID, caller.UserID, body)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "create comment", err)
	}
	conn, err := uc.db.GetCommentsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	if err := conn.CreateComment(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ── Update ────────────────────────────────────────────────────

func (uc *UseCase) UpdateComment(ctx context.Context, caller common.Caller, commentID uuid.UUID, body string) error {
	conn, err := uc.db.GetCommentsConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	comment, err := conn.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if !comment.BelongsTo(caller.UserID) {
		return domainerrors.New(domainerrors.CodeForbidden, "cannot edit another user's comment")
	}
	if err := comment.Edit(body); err != nil {
		return domainerrors.Wrap(domainerrors.CodeInvalidArgument, "edit comment", err)
	}
	if err := conn.UpdateComment(ctx, comment); err != nil {
		return err
	}
	return nil
}

// ── Delete ────────────────────────────────────────────────────

func (uc *UseCase) DeleteComment(ctx context.Context, caller common.Caller, commentID uuid.UUID) error {
	conn, err := uc.db.GetCommentsConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	comment, err := conn.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if !comment.BelongsTo(caller.UserID) {
		return domainerrors.New(domainerrors.CodeForbidden, "cannot delete another user's comment")
	}
	if err := conn.DeleteComment(ctx, commentID, caller.UserID); err != nil {
		return err
	}
	return nil
}

// ── List ──────────────────────────────────────────────────────

func (uc *UseCase) ListComments(
	ctx context.Context,
	taskID uuid.UUID,
	f filters.CommentsFilters,
) (common.Paginated[[]*domain.TaskComment], error) {
	conn, err := uc.db.GetCommentsConnection(ctx)
	if err != nil {
		return common.Paginated[[]*domain.TaskComment]{}, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.ListComments(ctx, taskID, f)
}
