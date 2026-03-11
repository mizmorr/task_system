package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskComment — комментарий к задаче (mutable)
type TaskComment struct {
	_ struct{}

	id        uuid.UUID
	taskID    uuid.UUID
	userID    uuid.UUID
	body      string
	createdAt time.Time
	updatedAt time.Time
}

func NewTaskComment(taskID, userID uuid.UUID, body string) (*TaskComment, error) {
	if body == "" {
		return nil, ErrCommentEmpty
	}
	return &TaskComment{
		id:        uuid.New(),
		taskID:    taskID,
		userID:    userID,
		body:      body,
		createdAt: time.Now(),
		updatedAt: time.Now(),
	}, nil
}

func NewTaskCommentFromRaw(id, taskID, userID uuid.UUID, body string, createdAt, updatedAt time.Time) *TaskComment {
	return &TaskComment{
		id:        id,
		taskID:    taskID,
		userID:    userID,
		body:      body,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (c *TaskComment) ID() uuid.UUID        { return c.id }
func (c *TaskComment) TaskID() uuid.UUID    { return c.taskID }
func (c *TaskComment) UserID() uuid.UUID    { return c.userID }
func (c *TaskComment) Body() string         { return c.body }
func (c *TaskComment) CreatedAt() time.Time { return c.createdAt }
func (c *TaskComment) UpdatedAt() time.Time { return c.updatedAt }

func (c *TaskComment) Edit(body string) error {
	if body == "" {
		return ErrCommentEmpty
	}
	c.body = body
	c.updatedAt = time.Now()
	return nil
}

func (c *TaskComment) BelongsTo(userID uuid.UUID) bool {
	return c.userID == userID
}
