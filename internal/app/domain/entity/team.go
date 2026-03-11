package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

var ErrTeamNameEmpty = errors.New("team name cannot be empty")

type Team struct {
	_ struct{}

	id          uuid.UUID
	name        string
	description string
	createdBy   uuid.UUID
	createdAt   time.Time
	updatedAt   time.Time
}

func NewTeam(name, description string, createdBy uuid.UUID) (*Team, error) {
	if name == "" {
		return nil, ErrTeamNameEmpty
	}
	return &Team{
		id:          uuid.New(),
		name:        name,
		description: description,
		createdBy:   createdBy,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
	}, nil
}

func NewTeamFromRaw(id, createdBy uuid.UUID, name, description string, createdAt, updatedAt time.Time) *Team {
	return &Team{
		id:          id,
		name:        name,
		description: description,
		createdBy:   createdBy,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (t *Team) ID() uuid.UUID        { return t.id }
func (t *Team) Name() string         { return t.name }
func (t *Team) Description() string  { return t.description }
func (t *Team) CreatedBy() uuid.UUID { return t.createdBy }
func (t *Team) CreatedAt() time.Time { return t.createdAt }
func (t *Team) UpdatedAt() time.Time { return t.updatedAt }

func (t *Team) UpdateName(name string) error {
	if name == "" {
		return ErrTeamNameEmpty
	}
	t.name = name
	t.updatedAt = time.Now()
	return nil
}

func (t *Team) UpdateDescription(desc string) {
	t.description = desc
	t.updatedAt = time.Now()
}

// TeamMember
type TeamMember struct {
	_ struct{}

	userID   uuid.UUID
	teamID   uuid.UUID
	role     valobjects.TeamRole
	joinedAt time.Time
}

func NewTeamMember(userID, teamID uuid.UUID, role valobjects.TeamRole) *TeamMember {
	return &TeamMember{
		userID:   userID,
		teamID:   teamID,
		role:     role,
		joinedAt: time.Now(),
	}
}

func NewTeamMemberFromRaw(userID, teamID uuid.UUID, role valobjects.TeamRole, joinedAt time.Time) *TeamMember {
	return &TeamMember{userID: userID, teamID: teamID, role: role, joinedAt: joinedAt}
}

func (m *TeamMember) UserID() uuid.UUID         { return m.userID }
func (m *TeamMember) TeamID() uuid.UUID         { return m.teamID }
func (m *TeamMember) Role() valobjects.TeamRole { return m.role }
func (m *TeamMember) JoinedAt() time.Time       { return m.joinedAt }

func (m *TeamMember) ChangeRole(role valobjects.TeamRole) { m.role = role }
func (m *TeamMember) CanManageMembers() bool              { return m.role.CanManageMembers() }
