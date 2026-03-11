package converters

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

func TeamFromGen(row gen.Team) (*domain.Team, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team uuid in db", err)
	}
	createdBy, err := uuid.Parse(row.CreatedBy)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team created_by uuid in db", err)
	}
	return domain.NewTeamFromRaw(
		id,
		createdBy,
		row.Name,
		row.Description.String,
		row.CreatedAt.Time,
		row.UpdatedAt.Time,
	), nil
}

func TeamMemberFromGen(row gen.TeamMember) (*domain.TeamMember, error) {
	userID, err := uuid.Parse(row.UserID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team_member user_id uuid in db", err)
	}
	teamID, err := uuid.Parse(row.TeamID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team_member team_id uuid in db", err)
	}
	role, err := valobjects.NewTeamRole(string(row.Role.TeamMembersRole))
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team_member role in db", err)
	}
	return domain.NewTeamMemberFromRaw(userID, teamID, role, row.JoinedAt.Time), nil
}

func TeamToCreateParams(t *domain.Team) gen.CreateTeamParams {
	return gen.CreateTeamParams{
		ID:          t.ID().String(),
		Name:        t.Name(),
		Description: sql.NullString{String: t.Description(), Valid: t.Description() != ""},
		CreatedBy:   t.CreatedBy().String(),
	}
}

func TeamToUpdateParams(t *domain.Team) gen.UpdateTeamParams {
	return gen.UpdateTeamParams{
		ID:          t.ID().String(),
		Name:        t.Name(),
		Description: sql.NullString{String: t.Description(), Valid: t.Description() != ""},
	}
}

func TeamMemberToAddParams(m *domain.TeamMember) gen.AddTeamMemberParams {
	return gen.AddTeamMemberParams{
		UserID: m.UserID().String(),
		TeamID: m.TeamID().String(),
		Role:   gen.NullTeamMembersRole{TeamMembersRole: gen.TeamMembersRole(m.Role()), Valid: true},
	}
}
