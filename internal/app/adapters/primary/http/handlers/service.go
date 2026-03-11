package handlers

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// ── Service ───────────────────────────────────────────────────

type Service struct {
	Tasks     TaskFacade
	Comments  CommentFacade
	Teams     TeamFacade
	Users     UserFacade
	Analytics AnalyticsFacade
}

func NewService(
	tasks TaskFacade,
	comments CommentFacade,
	teams TeamFacade,
	users UserFacade,
	analytics AnalyticsFacade,
) Service {
	return Service{
		Tasks:     tasks,
		Comments:  comments,
		Teams:     teams,
		Users:     users,
		Analytics: analytics,
	}
}

// ── TaskFacade ────────────────────────────────────────────────

type TaskFacade interface {
	CreateTask(ctx context.Context, caller common.Caller, title, description string, priority valobjects.TaskPriority, teamID uuid.UUID, dueDate *time.Time, assigneeID *uuid.UUID) (*domain.Task, error)
	GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	ListTasks(ctx context.Context, caller common.Caller, teamID uuid.UUID, f filters.ListTasksFilter) (common.Paginated[[]*domain.Task], error)
	UpdateTask(ctx context.Context, caller common.Caller, taskID uuid.UUID, title *string, description *string, priority *valobjects.TaskPriority, assigneeID *uuid.UUID, unassign bool, dueDate *time.Time, clearDueDate bool) (*domain.Task, error)
	ChangeStatus(ctx context.Context, caller common.Caller, taskID uuid.UUID, next valobjects.TaskStatus) (*domain.Task, error)
	DeleteTask(ctx context.Context, caller common.Caller, id uuid.UUID) error
	ListTaskHistory(ctx context.Context, taskID uuid.UUID, f filters.TaskHistoryFilters) (common.Paginated[[]*domain.TaskHistory], error)
}

// ── CommentFacade ─────────────────────────────────────────────

type CommentFacade interface {
	AddComment(ctx context.Context, caller common.Caller, taskID uuid.UUID, body string) (*domain.TaskComment, error)
	UpdateComment(ctx context.Context, caller common.Caller, commentID uuid.UUID, body string) error
	DeleteComment(ctx context.Context, caller common.Caller, commentID uuid.UUID) error
	ListComments(ctx context.Context, taskID uuid.UUID, f filters.CommentsFilters) (common.Paginated[[]*domain.TaskComment], error)
}

// ── TeamFacade ────────────────────────────────────────────────

type TeamFacade interface {
	CreateTeam(ctx context.Context, caller common.Caller, name, description string) (*domain.Team, error)
	GetTeam(ctx context.Context, id uuid.UUID) (*domain.Team, error)
	ListTeamsByUser(ctx context.Context, caller common.Caller, f filters.TeamsFilters) (common.Paginated[[]*domain.Team], error)
	UpdateTeam(ctx context.Context, caller common.Caller, teamID uuid.UUID, name, description string) (*domain.Team, error)
	DeleteTeam(ctx context.Context, caller common.Caller, teamID uuid.UUID) error
	AddMember(ctx context.Context, caller common.Caller, teamID, userID uuid.UUID, role valobjects.TeamRole) (*domain.TeamMember, error)
	GetMember(ctx context.Context, teamID, userID uuid.UUID) (*domain.TeamMember, error)
	ListMembers(ctx context.Context, teamID uuid.UUID) ([]*domain.TeamMember, error)
	UpdateMemberRole(ctx context.Context, caller common.Caller, teamID, userID uuid.UUID, role valobjects.TeamRole) error
	RemoveMember(ctx context.Context, caller common.Caller, teamID, userID uuid.UUID) error
}

// ── UserFacade ────────────────────────────────────────────────

type UserFacade interface {
	CreateUser(ctx context.Context, email, name, password string) (*domain.User, error)
	UpdateName(ctx context.Context, caller common.Caller, name string) (*domain.User, error)
	UpdateEmail(ctx context.Context, caller common.Caller, email string) (*domain.User, error)
	Login(ctx context.Context, email string, password string) (accessToken string, err error)
}

// ── AnalyticsFacade ───────────────────────────────────────────

type AnalyticsFacade interface {
	GetTeamStats(ctx context.Context, caller common.Caller, teamID uuid.UUID) (*domain.TeamStats, error)
	GetTeamLeaderboard(ctx context.Context, caller common.Caller, teamID uuid.UUID) ([]*domain.LeaderboardEntry, error)
}
