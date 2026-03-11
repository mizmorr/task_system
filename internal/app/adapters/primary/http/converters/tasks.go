package converters

import (
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	gen "github.com/mizmorr/task_system/internal/httpapi"
)

// Task converts a domain.Task to the OAS TaskResponse.
func Task(t *domain.Task) *gen.TaskResponse {
	resp := &gen.TaskResponse{
		ID:          t.ID(),
		Title:       t.Title(),
		Status:      gen.TaskStatus(t.Status()),
		Priority:    gen.TaskPriority(t.Priority()),
		TeamID:      t.TeamID(),
		CreatedBy:   t.CreatedBy(),
		CreatedAt:   t.CreatedAt(),
		UpdatedAt:   t.UpdatedAt(),
		Description: Opt(t.Description(), gen.NewOptNilString),
		AssigneeID:  OptFromPtr(t.AssigneeID(), gen.NewOptNilUUID),
		DueDate:     OptFromPtr(t.DueDate(), gen.NewOptNilDate),
	}

	return resp
}

// TaskHistory converts a domain.TaskHistory to the OAS TaskHistoryEntry.
func TaskHistory(h *domain.TaskHistory) gen.TaskHistoryEntry {
	return gen.TaskHistoryEntry{
		ID:            h.ID(),
		TaskID:        h.TaskID(),
		ChangedBy:     h.ChangedBy(),
		ChangedByName: "", // enriched at DB layer when needed
		FieldName:     h.FieldName(),
		OldValue:      gen.NilString{Value: h.OldValue()},
		NewValue:      gen.NilString{Value: h.NewValue()},
		CreatedAt:     h.CreatedAt(),
	}
}

// Comment converts a domain.TaskComment to the OAS CommentResponse.
func Comment(c *domain.TaskComment) gen.CommentResponse {
	return gen.CommentResponse{
		ID:        c.ID(),
		TaskID:    c.TaskID(),
		UserID:    c.UserID(),
		Body:      c.Body(),
		CreatedAt: c.CreatedAt(),
		UpdatedAt: c.UpdatedAt(),
	}
}
