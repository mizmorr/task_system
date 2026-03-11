package converters

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

func TaskFromGen(row gen.Task) (*domain.Task, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task uuid in db", err)
	}
	teamID, err := uuid.Parse(row.TeamID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task team_id uuid in db", err)
	}
	createdBy, err := uuid.Parse(row.CreatedBy)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task created_by uuid in db", err)
	}

	var assigneeID *uuid.UUID
	if row.AssigneeID.Valid {
		parsed, err := uuid.Parse(row.AssigneeID.String)
		if err != nil {
			return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task assignee_id uuid in db", err)
		}
		assigneeID = &parsed
	}

	status, err := valobjects.NewTaskStatus(string(row.Status.TasksStatus))
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task status in db", err)
	}
	priority, err := valobjects.NewTaskPriority(string(row.Priority.TasksPriority))
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task priority in db", err)
	}

	var dueDate *time.Time
	if row.DueDate.Valid {
		t := row.DueDate.Time
		dueDate = &t
	}

	return domain.NewTaskFromRaw(
		id, teamID, createdBy,
		assigneeID,
		row.Title, row.Description.String,
		status, priority,
		dueDate,
		row.CreatedAt.Time, row.UpdatedAt.Time,
	), nil
}

func TaskToCreateParams(t *domain.Task) gen.CreateTaskParams {
	var assigneeID sql.NullString
	if t.AssigneeID() != nil {
		assigneeID = sql.NullString{String: t.AssigneeID().String(), Valid: true}
	}
	var dueDate sql.NullTime
	if t.DueDate() != nil {
		dueDate = sql.NullTime{Time: *t.DueDate(), Valid: true}
	}
	return gen.CreateTaskParams{
		ID:          t.ID().String(),
		Title:       t.Title(),
		Description: sql.NullString{String: t.Description(), Valid: t.Description() != ""},
		Status:      gen.NullTasksStatus{TasksStatus: gen.TasksStatus(t.Status()), Valid: true},
		Priority:    gen.NullTasksPriority{TasksPriority: gen.TasksPriority(t.Priority()), Valid: true},
		TeamID:      t.TeamID().String(),
		AssigneeID:  assigneeID,
		CreatedBy:   t.CreatedBy().String(),
		DueDate:     dueDate,
	}
}

func TaskToUpdateParams(t *domain.Task) gen.UpdateTaskParams {
	var assigneeID sql.NullString
	if t.AssigneeID() != nil {
		assigneeID = sql.NullString{String: t.AssigneeID().String(), Valid: true}
	}
	var dueDate sql.NullTime
	if t.DueDate() != nil {
		dueDate = sql.NullTime{Time: *t.DueDate(), Valid: true}
	}
	return gen.UpdateTaskParams{
		ID:          t.ID().String(),
		Title:       t.Title(),
		Description: sql.NullString{String: t.Description(), Valid: t.Description() != ""},
		Status:      gen.NullTasksStatus{TasksStatus: gen.TasksStatus(t.Status()), Valid: true},
		Priority:    gen.NullTasksPriority{TasksPriority: gen.TasksPriority(t.Priority()), Valid: true},
		AssigneeID:  assigneeID,
		DueDate:     dueDate,
	}
}

func TaskCommentFromGen(row gen.TaskComment) (*domain.TaskComment, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_comment uuid in db", err)
	}
	taskID, err := uuid.Parse(row.TaskID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_comment task_id uuid in db", err)
	}
	userID, err := uuid.Parse(row.UserID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_comment user_id uuid in db", err)
	}
	return domain.NewTaskCommentFromRaw(
		id, taskID, userID,
		row.Comment,
		row.CreatedAt.Time,
		row.UpdatedAt.Time,
	), nil
}

func TaskCommentFromGenRow(row gen.ListCommentsByTaskRow) (*domain.TaskComment, error) {
	return TaskCommentFromGen(gen.TaskComment{
		ID:        row.ID,
		TaskID:    row.TaskID,
		UserID:    row.UserID,
		Comment:   row.Comment,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	})
}

func TaskCommentToCreateParams(c *domain.TaskComment) gen.CreateCommentParams {
	return gen.CreateCommentParams{
		ID:      c.ID().String(),
		TaskID:  c.TaskID().String(),
		UserID:  c.UserID().String(),
		Comment: c.Body(),
	}
}

func TaskCommentToUpdateParams(c *domain.TaskComment) gen.UpdateCommentParams {
	return gen.UpdateCommentParams{
		ID:        c.ID().String(),
		UserID:    c.UserID().String(),
		Comment:   c.Body(),
		UpdatedAt: sql.NullTime{Time: c.UpdatedAt(), Valid: true},
	}
}
