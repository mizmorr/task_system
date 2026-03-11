package handlers

import (
	"context"

	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/converters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	gen "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// CreateTask implements createTask operation.
//
// POST /api/v1/tasks
func (h Handlers) CreateTask(ctx context.Context, req *gen.TaskCreate) (gen.CreateTaskRes, error) {
	caller, _ := common.GetCaller(ctx)

	task, err := h.svc.Tasks.CreateTask(
		ctx, caller,
		req.Title,
		req.Description.Or(""),
		valobjects.TaskPriority(req.Priority),
		req.TeamID,
		converters.OptToPtr(req.DueDate),
		converters.OptToPtr(req.AssigneeID),
	)
	if err != nil {
		return nil, err
	}
	return converters.Task(task), nil
}

// GetTask implements getTask operation.
//
// GET /api/v1/tasks/{id}
func (h Handlers) GetTask(ctx context.Context, params gen.GetTaskParams) (gen.GetTaskRes, error) {
	task, err := h.svc.Tasks.GetTask(ctx, params.ID)
	if err != nil {
		return nil, err
	}
	return converters.Task(task), nil
}

// ListTasks implements listTasks operation.
//
// GET /api/v1/tasks
func (h Handlers) ListTasks(ctx context.Context, params gen.ListTasksParams) (gen.ListTasksRes, error) {
	caller, _ := common.GetCaller(ctx)

	limit := params.Limit.Or(20)
	offset := params.Offset.Or(0)
	//nolint:gosec
	f := filters.ListTasksFilter{
		BaseFilters: filters.BaseFilters{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	}
	if s, ok := params.Status.Get(); ok {
		st := valobjects.TaskStatus(s)
		f.Status = &st
	}
	if a, ok := params.AssigneeID.Get(); ok {
		f.AssigneeID = &a
	}

	page, err := h.svc.Tasks.ListTasks(ctx, caller, params.TeamID, f)
	if err != nil {
		return nil, err
	}

	items := make([]gen.TaskResponse, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, *converters.Task(t))
	}
	return &gen.TaskListResponse{
		Total:   int(page.Total),
		Limit:   int(page.Limit),
		Offset:  int(page.Offset),
		HasMore: page.HasMore,
		Items:   items,
	}, nil
}

// UpdateTask implements updateTask operation.
//
// PUT /api/v1/tasks/{id}
func (h Handlers) UpdateTask(ctx context.Context, req *gen.TaskUpdate, params gen.UpdateTaskParams) (gen.UpdateTaskRes, error) {
	caller, _ := common.GetCaller(ctx)

	prio, hasPrio := req.Priority.Get()
	var priority *valobjects.TaskPriority
	if hasPrio {
		p := valobjects.TaskPriority(prio)
		priority = &p
	}

	task, err := h.svc.Tasks.UpdateTask(
		ctx, caller, params.ID,
		converters.OptToPtr(req.Title),
		converters.OptToPtr(req.Description),
		priority,
		converters.OptToPtr(req.AssigneeID),
		req.AssigneeID.IsNull(),
		converters.OptToPtr(req.DueDate),
		req.DueDate.IsNull(),
	)
	if err != nil {
		return nil, err
	}
	return converters.Task(task), nil
}

// UpdateTaskStatus implements updateTaskStatus operation.
//
// PATCH /api/v1/tasks/{id}/status
func (h Handlers) UpdateTaskStatus(ctx context.Context, req *gen.TaskStatusUpdate, params gen.UpdateTaskStatusParams) (gen.UpdateTaskStatusRes, error) {
	caller, _ := common.GetCaller(ctx)
	task, err := h.svc.Tasks.ChangeStatus(ctx, caller, params.ID, valobjects.TaskStatus(req.Status))
	if err != nil {
		return nil, err
	}
	return converters.Task(task), nil
}

// DeleteTask implements deleteTask operation.
//
// DELETE /api/v1/tasks/{id}
func (h Handlers) DeleteTask(ctx context.Context, params gen.DeleteTaskParams) (gen.DeleteTaskRes, error) {
	caller, _ := common.GetCaller(ctx)
	if err := h.svc.Tasks.DeleteTask(ctx, caller, params.ID); err != nil {
		return nil, err
	}
	return &gen.DeleteTaskNoContent{}, nil
}

// ListTaskHistory implements listTaskHistory operation.
//
// GET /api/v1/tasks/{id}/history
func (h Handlers) ListTaskHistory(ctx context.Context, params gen.ListTaskHistoryParams) (gen.ListTaskHistoryRes, error) {
	limit := params.Limit.Or(20)
	offset := params.Offset.Or(0)
	//nolint:gosec
	f := filters.TaskHistoryFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	}

	page, err := h.svc.Tasks.ListTaskHistory(ctx, params.ID, f)
	if err != nil {
		return nil, err
	}

	items := make([]gen.TaskHistoryEntry, 0, len(page.Items))
	for _, entry := range page.Items {
		items = append(items, converters.TaskHistory(entry))
	}
	return &gen.TaskHistoryListResponse{
		Total:   int(page.Total),
		Limit:   int(page.Limit),
		Offset:  int(page.Offset),
		HasMore: page.HasMore,
		Items:   items,
	}, nil
}
