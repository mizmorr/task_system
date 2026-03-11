package teams

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type Database interface {
	GetTeamsConnection(ctx context.Context) (Connection, error)
}

type Connection interface {
	StartTeamsTransaction(ctx context.Context) (Connection, common.Finalizer, error)
	Close()

	// Teams
	CreateTeam(ctx context.Context, team *domain.Team) error
	GetTeamByID(ctx context.Context, id uuid.UUID) (*domain.Team, error)
	ListTeamsByUser(ctx context.Context, userID uuid.UUID, f filters.TeamsFilters) (common.Paginated[[]*domain.Team], error)
	UpdateTeam(ctx context.Context, team *domain.Team) error
	DeleteTeam(ctx context.Context, id uuid.UUID) error

	// Members
	AddTeamMember(ctx context.Context, m *domain.TeamMember) error
	GetTeamMember(ctx context.Context, userID, teamID uuid.UUID) (*domain.TeamMember, error)
	ListTeamMembers(ctx context.Context, teamID uuid.UUID) ([]*domain.TeamMember, error)
	UpdateMemberRole(ctx context.Context, userID, teamID uuid.UUID, role valobjects.TeamRole) error
	RemoveTeamMember(ctx context.Context, userID, teamID uuid.UUID) error
}
