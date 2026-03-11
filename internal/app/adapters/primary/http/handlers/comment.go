package handlers

import (
	"context"

	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/converters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	gen "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// CreateComment implements createComment operation.
//
// POST /api/v1/tasks/{id}/comments
func (h Handlers) CreateComment(ctx context.Context, req *gen.CommentCreate, params gen.CreateCommentParams) (gen.CreateCommentRes, error) {
	caller, _ := common.GetCaller(ctx)
	comment, err := h.svc.Comments.AddComment(ctx, caller, params.ID, req.Body)
	if err != nil {
		return nil, err
	}
	r := converters.Comment(comment)
	return &r, nil
}

// ListComments implements listComments operation.
//
// GET /api/v1/tasks/{id}/comments
func (h Handlers) ListComments(ctx context.Context, params gen.ListCommentsParams) (gen.ListCommentsRes, error) {
	limit := params.Limit.Or(20)
	offset := params.Offset.Or(0)

	//nolint:gosec
	f := filters.CommentsFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	}

	page, err := h.svc.Comments.ListComments(ctx, params.ID, f)
	if err != nil {
		return nil, err
	}

	items := make([]gen.CommentResponse, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, converters.Comment(c))
	}
	return &gen.CommentListResponse{
		Total:   int(page.Total),
		Limit:   int(page.Limit),
		Offset:  int(page.Offset),
		HasMore: page.HasMore,
		Items:   items,
	}, nil
}
