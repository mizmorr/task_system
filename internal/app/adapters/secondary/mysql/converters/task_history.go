package converters

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

func TaskHistoryFromGenRow(row gen.ListTaskHistoryRow) (*domain.TaskHistory, error) {
	return TaskHistoryFromGen(gen.TaskHistory{
		ID:        row.ID,
		TaskID:    row.TaskID,
		ChangedBy: row.ChangedBy,
		FieldName: row.FieldName,
		OldValue:  row.OldValue,
		NewValue:  row.NewValue,
		CreatedAt: row.CreatedAt,
	})
}

func TaskHistoryFromGen(row gen.TaskHistory) (*domain.TaskHistory, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_history uuid in db", err)
	}
	taskID, err := uuid.Parse(row.TaskID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_history task_id uuid in db", err)
	}
	changedBy, err := uuid.Parse(row.ChangedBy)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid task_history changed_by uuid in db", err)
	}
	return domain.NewTaskHistoryFromRaw(
		id, taskID, changedBy,
		row.FieldName,
		row.OldValue.String,
		row.NewValue.String,
		row.CreatedAt.Time,
	), nil
}

func TaskHistoryToCreateParams(h *domain.TaskHistory) gen.CreateTaskHistoryParams {
	return gen.CreateTaskHistoryParams{
		ID:        h.ID().String(),
		TaskID:    h.TaskID().String(),
		ChangedBy: h.ChangedBy().String(),
		FieldName: h.FieldName(),
		OldValue:  sql.NullString{String: h.OldValue(), Valid: h.OldValue() != ""},
		NewValue:  sql.NullString{String: h.NewValue(), Valid: h.NewValue() != ""},
	}
}
