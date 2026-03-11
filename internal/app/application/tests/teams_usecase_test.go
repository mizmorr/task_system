package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mizmorr/task_system/internal/app/application/usecases/teams"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// ── setup ─────────────────────────────────────────────────────

type teamsTestEnv struct {
	uc    *teams.UseCase
	db    *MockTeamsDatabase
	conn  *MockTeamsConnection
	fin   *MockFinalizer
	authz *MockAuthz
}

// newTeamsEnv creates UseCase with mocked dependencies.
// GetTeamsConnection and Close use Maybe() so they don't fail if not called.
func newTeamsEnv(t *testing.T) *teamsTestEnv {
	t.Helper()
	db := new(MockTeamsDatabase)
	conn := new(MockTeamsConnection)
	fin := new(MockFinalizer)
	az := new(MockAuthz)

	db.On("GetTeamsConnection", mock.Anything).Return(conn, nil).Maybe()
	conn.On("Close").Return().Maybe()

	uc := teams.NewUseCase(db, az, DiscardLogger())

	return &teamsTestEnv{uc: uc, db: db, conn: conn, fin: fin, authz: az}
}

// withTeamsTx registers StartTeamsTransaction + Rollback on the connection.
func withTeamsTx(env *teamsTestEnv) {
	env.conn.On("StartTeamsTransaction", mock.Anything).Return(env.conn, env.fin, nil)
	env.fin.On("Rollback").Return(false, nil)
}

func (e *teamsTestEnv) assertExpectations(t *testing.T) {
	t.Helper()
	e.db.AssertExpectations(t)
	e.conn.AssertExpectations(t)
	e.fin.AssertExpectations(t)
	e.authz.AssertExpectations(t)
}

// helpers for building domain objects

func newTestTeam(t *testing.T) *domain.Team {
	t.Helper()
	team, err := domain.NewTeam("Test Team", "description", TestCaller.UserID)
	require.NoError(t, err)
	return team
}

func newTestMember(userID, teamID uuid.UUID, role valobjects.TeamRole) *domain.TeamMember {
	return domain.NewTeamMember(userID, teamID, role)
}

// ── CreateTeam ────────────────────────────────────────────────

func TestCreateTeam_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.conn.On("CreateTeam", mock.Anything, mock.AnythingOfType("*domain.Team")).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.AnythingOfType("*domain.TeamMember")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	team, err := env.uc.CreateTeam(context.Background(), TestCaller, "New Team", "a description")

	require.NoError(t, err)
	assert.Equal(t, "New Team", team.Name())
	assert.Equal(t, "a description", team.Description())
	assert.Equal(t, TestCaller.UserID, team.CreatedBy())
	env.assertExpectations(t)
}

func TestCreateTeam_EmptyName(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	// No transaction opened — validation fails before any DB call
	_, err := env.uc.CreateTeam(context.Background(), TestCaller, "", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInvalidArgument, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTeam_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.conn.On("CreateTeam", mock.Anything, mock.Anything).Return(errors.New("db error"))

	_, err := env.uc.CreateTeam(context.Background(), TestCaller, "Team", "desc")

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestCreateTeam_AddMemberError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.conn.On("CreateTeam", mock.Anything, mock.Anything).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.Anything).Return(errors.New("db error"))

	_, err := env.uc.CreateTeam(context.Background(), TestCaller, "Team", "desc")

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestCreateTeam_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.conn.On("CreateTeam", mock.Anything, mock.Anything).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	_, err := env.uc.CreateTeam(context.Background(), TestCaller, "Team", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTeam_ConnectionError(t *testing.T) {
	t.Parallel()
	db := new(MockTeamsDatabase)
	az := new(MockAuthz)
	db.On("GetTeamsConnection", mock.Anything).Return(nil, errors.New("connection refused"))

	uc := teams.NewUseCase(db, az, DiscardLogger())

	_, err := uc.CreateTeam(context.Background(), TestCaller, "Team", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
}

// ── GetTeam ───────────────────────────────────────────────────

func TestGetTeam_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	team := newTestTeam(t)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)

	got, err := env.uc.GetTeam(context.Background(), team.ID())

	require.NoError(t, err)
	assert.Equal(t, team.ID(), got.ID())
	assert.Equal(t, team.Name(), got.Name())
	env.assertExpectations(t)
}

func TestGetTeam_NotFound(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	id := uuid.New()
	env.conn.On("GetTeamByID", mock.Anything, id).Return(nil, domainerrors.New(domainerrors.CodeNotFound, "team not found"))

	_, err := env.uc.GetTeam(context.Background(), id)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
	env.assertExpectations(t)
}

// ── ListTeamsByUser ───────────────────────────────────────────

func TestListTeamsByUser_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	team1 := newTestTeam(t)
	team2, _ := domain.NewTeam("Other Team", "", TestCaller.UserID)
	f := filters.TeamsFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  20,
			Offset: 0,
		},
	}
	expected := common.Paginated[[]*domain.Team]{
		Items:  []*domain.Team{team1, team2},
		Total:  2,
		Limit:  20,
		Offset: 0,
	}
	env.conn.On("ListTeamsByUser", mock.Anything, TestCaller.UserID, f).Return(expected, nil)

	got, err := env.uc.ListTeamsByUser(context.Background(), TestCaller, f)

	require.NoError(t, err)
	assert.Equal(t, expected, got)
	env.assertExpectations(t)
}

func TestListTeamsByUser_Empty(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	f := filters.TeamsFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  20,
			Offset: 0,
		},
	}
	expected := common.Paginated[[]*domain.Team]{
		Items:  []*domain.Team{},
		Total:  0,
		Limit:  20,
		Offset: 0,
	}
	env.conn.On("ListTeamsByUser", mock.Anything, TestCaller.UserID, f).Return(expected, nil)

	got, err := env.uc.ListTeamsByUser(context.Background(), TestCaller, f)

	require.NoError(t, err)
	assert.Equal(t, expected, got)
	env.assertExpectations(t)
}

func TestListTeamsByUser_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	f := filters.TeamsFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  20,
			Offset: 0,
		},
	}
	env.conn.On("ListTeamsByUser", mock.Anything, TestCaller.UserID, f).Return(common.Paginated[[]*domain.Team]{}, errors.New("db error"))

	_, err := env.uc.ListTeamsByUser(context.Background(), TestCaller, f)

	require.Error(t, err)
	env.assertExpectations(t)
}

// ── UpdateTeam ────────────────────────────────────────────────

func TestUpdateTeam_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	team := newTestTeam(t)
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, team.ID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)
	env.conn.On("UpdateTeam", mock.Anything, mock.AnythingOfType("*domain.Team")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	got, err := env.uc.UpdateTeam(context.Background(), TestCaller, team.ID(), "Updated Name", "new desc")

	require.NoError(t, err)
	assert.Equal(t, "Updated Name", got.Name())
	assert.Equal(t, "new desc", got.Description())
	env.assertExpectations(t)
}

func TestUpdateTeam_NameOnly(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	team := newTestTeam(t)
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, team.ID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)
	env.conn.On("UpdateTeam", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	got, err := env.uc.UpdateTeam(context.Background(), TestCaller, team.ID(), "New Name", "")

	require.NoError(t, err)
	assert.Equal(t, "New Name", got.Name())
	env.assertExpectations(t)
}

func TestUpdateTeam_EmptyNameSkipped(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	// Passing empty name should keep the old name (no update)
	team := newTestTeam(t)
	originalName := team.Name()
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, team.ID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)
	env.conn.On("UpdateTeam", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	got, err := env.uc.UpdateTeam(context.Background(), TestCaller, team.ID(), "", "new desc only")

	require.NoError(t, err)
	assert.Equal(t, originalName, got.Name())
	assert.Equal(t, "new desc only", got.Description())
	env.assertExpectations(t)
}

func TestUpdateTeam_Forbidden(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	teamID := uuid.New()
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient permissions")
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleManager).Return(forbiddenErr)

	_, err := env.uc.UpdateTeam(context.Background(), TestCaller, teamID, "Name", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestUpdateTeam_TeamNotFound(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	teamID := uuid.New()
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, teamID).Return(nil, domainerrors.New(domainerrors.CodeNotFound, "team not found"))

	_, err := env.uc.UpdateTeam(context.Background(), TestCaller, teamID, "Name", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
	env.assertExpectations(t)
}

func TestUpdateTeam_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	team := newTestTeam(t)
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, team.ID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)
	env.conn.On("UpdateTeam", mock.Anything, mock.Anything).Return(errors.New("db error"))

	_, err := env.uc.UpdateTeam(context.Background(), TestCaller, team.ID(), "Name", "desc")

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestUpdateTeam_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	team := newTestTeam(t)
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, team.ID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTeamByID", mock.Anything, team.ID()).Return(team, nil)
	env.conn.On("UpdateTeam", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	_, err := env.uc.UpdateTeam(context.Background(), TestCaller, team.ID(), "Name", "desc")

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

// ── DeleteTeam ────────────────────────────────────────────────

func TestDeleteTeam_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	teamID := TestTeamID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("DeleteTeam", mock.Anything, teamID).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	err := env.uc.DeleteTeam(context.Background(), TestCaller, teamID)

	require.NoError(t, err)
	env.assertExpectations(t)
}

func TestDeleteTeam_Forbidden_NotAdmin(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	teamID := TestTeamID
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient permissions")
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleAdmin).Return(forbiddenErr)

	err := env.uc.DeleteTeam(context.Background(), TestCaller, teamID)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestDeleteTeam_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	teamID := TestTeamID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("DeleteTeam", mock.Anything, teamID).Return(errors.New("db error"))

	err := env.uc.DeleteTeam(context.Background(), TestCaller, teamID)

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestDeleteTeam_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	teamID := TestTeamID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, teamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("DeleteTeam", mock.Anything, teamID).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	err := env.uc.DeleteTeam(context.Background(), TestCaller, teamID)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

// ── AddMember ─────────────────────────────────────────────────

func TestAddMember_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	newUserID := uuid.New()
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.AnythingOfType("*domain.TeamMember")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	member, err := env.uc.AddMember(context.Background(), TestCaller, TestTeamID, newUserID, valobjects.TeamRoleMember)

	require.NoError(t, err)
	assert.Equal(t, newUserID, member.UserID())
	assert.Equal(t, TestTeamID, member.TeamID())
	assert.Equal(t, valobjects.TeamRoleMember, member.Role())
	env.assertExpectations(t)
}

func TestAddMember_AddManager(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	newUserID := uuid.New()
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.AnythingOfType("*domain.TeamMember")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	member, err := env.uc.AddMember(context.Background(), TestCaller, TestTeamID, newUserID, valobjects.TeamRoleManager)

	require.NoError(t, err)
	assert.Equal(t, valobjects.TeamRoleManager, member.Role())
	env.assertExpectations(t)
}

func TestAddMember_Forbidden_NotManager(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient permissions")
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(forbiddenErr)

	_, err := env.uc.AddMember(context.Background(), TestCaller, TestTeamID, uuid.New(), valobjects.TeamRoleMember)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestAddMember_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.Anything).Return(errors.New("db error"))

	_, err := env.uc.AddMember(context.Background(), TestCaller, TestTeamID, uuid.New(), valobjects.TeamRoleMember)

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestAddMember_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("AddTeamMember", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	_, err := env.uc.AddMember(context.Background(), TestCaller, TestTeamID, uuid.New(), valobjects.TeamRoleMember)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

// ── GetMember ─────────────────────────────────────────────────

func TestGetMember_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	member := newTestMember(TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin)
	env.conn.On("GetTeamMember", mock.Anything, TestCaller.UserID, TestTeamID).Return(member, nil)

	got, err := env.uc.GetMember(context.Background(), TestTeamID, TestCaller.UserID)

	require.NoError(t, err)
	assert.Equal(t, TestCaller.UserID, got.UserID())
	assert.Equal(t, valobjects.TeamRoleAdmin, got.Role())
	env.assertExpectations(t)
}

func TestGetMember_NotFound(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	env.conn.On("GetTeamMember", mock.Anything, TestCaller.UserID, TestTeamID).
		Return(nil, domainerrors.New(domainerrors.CodeNotFound, "member not found"))

	_, err := env.uc.GetMember(context.Background(), TestTeamID, TestCaller.UserID)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
	env.assertExpectations(t)
}

// ── ListMembers ───────────────────────────────────────────────

func TestListMembers_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	m1 := newTestMember(TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin)
	m2 := newTestMember(TestOtherCaller.UserID, TestTeamID, valobjects.TeamRoleMember)
	env.conn.On("ListTeamMembers", mock.Anything, TestTeamID).Return([]*domain.TeamMember{m1, m2}, nil)

	got, err := env.uc.ListMembers(context.Background(), TestTeamID)

	require.NoError(t, err)
	assert.Len(t, got, 2)
	env.assertExpectations(t)
}

func TestListMembers_Empty(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	env.conn.On("ListTeamMembers", mock.Anything, TestTeamID).Return([]*domain.TeamMember{}, nil)

	got, err := env.uc.ListMembers(context.Background(), TestTeamID)

	require.NoError(t, err)
	assert.Empty(t, got)
	env.assertExpectations(t)
}

func TestListMembers_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	env.conn.On("ListTeamMembers", mock.Anything, TestTeamID).Return(nil, errors.New("db error"))

	_, err := env.uc.ListMembers(context.Background(), TestTeamID)

	require.Error(t, err)
	env.assertExpectations(t)
}

// ── UpdateMemberRole ──────────────────────────────────────────

func TestUpdateMemberRole_Success(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("UpdateMemberRole", mock.Anything, targetUserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	err := env.uc.UpdateMemberRole(context.Background(), TestCaller, TestTeamID, targetUserID, valobjects.TeamRoleManager)

	require.NoError(t, err)
	env.assertExpectations(t)
}

func TestUpdateMemberRole_Forbidden_NotAdmin(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	targetUserID := TestOtherCaller.UserID
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient permissions")
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin).Return(forbiddenErr)

	err := env.uc.UpdateMemberRole(context.Background(), TestCaller, TestTeamID, targetUserID, valobjects.TeamRoleManager)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestUpdateMemberRole_CannotChangeSelf(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)

	// caller tries to change their own role — authz passes, but usecase rejects
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin).Return(nil)

	err := env.uc.UpdateMemberRole(context.Background(), TestCaller, TestTeamID, TestCaller.UserID, valobjects.TeamRoleMember)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.authz.AssertExpectations(t)
}

func TestUpdateMemberRole_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("UpdateMemberRole", mock.Anything, targetUserID, TestTeamID, valobjects.TeamRoleManager).Return(errors.New("db error"))

	err := env.uc.UpdateMemberRole(context.Background(), TestCaller, TestTeamID, targetUserID, valobjects.TeamRoleManager)

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestUpdateMemberRole_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleAdmin).Return(nil)
	env.conn.On("UpdateMemberRole", mock.Anything, targetUserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	err := env.uc.UpdateMemberRole(context.Background(), TestCaller, TestTeamID, targetUserID, valobjects.TeamRoleManager)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

// ── RemoveMember ──────────────────────────────────────────────

func TestRemoveMember_Success_ManagerRemovesOther(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	// caller != targetUser → authz check required
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("RemoveTeamMember", mock.Anything, targetUserID, TestTeamID).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, targetUserID)

	require.NoError(t, err)
	env.assertExpectations(t)
}

func TestRemoveMember_Success_SelfLeave(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	// caller == targetUser → no authz check (self-leave allowed)
	env.conn.On("RemoveTeamMember", mock.Anything, TestCaller.UserID, TestTeamID).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, TestCaller.UserID)

	require.NoError(t, err)
	env.authz.AssertNotCalled(t, "RequireTeamRole", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	env.assertExpectations(t)
}

func TestRemoveMember_Forbidden_NotManager(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient permissions")
	// caller != targetUser → authz check, which fails
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(forbiddenErr)

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, targetUserID)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestRemoveMember_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("RemoveTeamMember", mock.Anything, targetUserID, TestTeamID).Return(errors.New("db error"))

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, targetUserID)

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestRemoveMember_CommitError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	targetUserID := TestOtherCaller.UserID
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleManager).Return(nil)
	env.conn.On("RemoveTeamMember", mock.Anything, targetUserID, TestTeamID).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, targetUserID)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

func TestRemoveMember_SelfLeave_DBError(t *testing.T) {
	t.Parallel()
	env := newTeamsEnv(t)
	withTeamsTx(env)

	env.conn.On("RemoveTeamMember", mock.Anything, TestCaller.UserID, TestTeamID).Return(errors.New("db error"))

	err := env.uc.RemoveMember(context.Background(), TestCaller, TestTeamID, TestCaller.UserID)

	require.Error(t, err)
	env.assertExpectations(t)
}
