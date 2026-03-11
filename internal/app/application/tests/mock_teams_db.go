package tests

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/mizmorr/task_system/internal/app/application/usecases/teams"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// Compile-time checks.
var (
	_ teams.Database   = (*MockTeamsDatabase)(nil)
	_ teams.Connection = (*MockTeamsConnection)(nil)
)

// ── Database ──────────────────────────────────────────────────

type MockTeamsDatabase struct {
	mock.Mock
}

func (m *MockTeamsDatabase) GetTeamsConnection(ctx context.Context) (teams.Connection, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(teams.Connection), args.Error(1)
}

// ── Connection ────────────────────────────────────────────────

type MockTeamsConnection struct {
	mock.Mock
}

func (m *MockTeamsConnection) StartTeamsTransaction(ctx context.Context) (teams.Connection, common.Finalizer, error) {
	args := m.Called(ctx)
	return args.Get(0).(teams.Connection), args.Get(1).(common.Finalizer), args.Error(2)
}

func (m *MockTeamsConnection) Close() {
	m.Called()
}

// Teams

func (m *MockTeamsConnection) CreateTeam(ctx context.Context, team *domain.Team) error {
	return m.Called(ctx, team).Error(0)
}

func (m *MockTeamsConnection) GetTeamByID(ctx context.Context, id uuid.UUID) (*domain.Team, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Team), args.Error(1)
}

func (m *MockTeamsConnection) ListTeamsByUser(ctx context.Context, userID uuid.UUID, f filters.TeamsFilters) (common.Paginated[[]*domain.Team], error) {
	args := m.Called(ctx, userID, f)
	if args.Get(0) == nil {
		return common.Paginated[[]*domain.Team]{}, args.Error(1)
	}
	return args.Get(0).(common.Paginated[[]*domain.Team]), args.Error(1)
}

func (m *MockTeamsConnection) UpdateTeam(ctx context.Context, team *domain.Team) error {
	return m.Called(ctx, team).Error(0)
}

func (m *MockTeamsConnection) DeleteTeam(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

// Members

func (m *MockTeamsConnection) AddTeamMember(ctx context.Context, member *domain.TeamMember) error {
	return m.Called(ctx, member).Error(0)
}

func (m *MockTeamsConnection) GetTeamMember(ctx context.Context, userID, teamID uuid.UUID) (*domain.TeamMember, error) {
	args := m.Called(ctx, userID, teamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.TeamMember), args.Error(1)
}

func (m *MockTeamsConnection) ListTeamMembers(ctx context.Context, teamID uuid.UUID) ([]*domain.TeamMember, error) {
	args := m.Called(ctx, teamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.TeamMember), args.Error(1)
}

func (m *MockTeamsConnection) UpdateMemberRole(ctx context.Context, userID, teamID uuid.UUID, role valobjects.TeamRole) error {
	return m.Called(ctx, userID, teamID, role).Error(0)
}

func (m *MockTeamsConnection) RemoveTeamMember(ctx context.Context, userID, teamID uuid.UUID) error {
	return m.Called(ctx, userID, teamID).Error(0)
}
