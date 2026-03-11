package mysql

import (
	"context"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/mizmorr/task_system/internal/pkg/sqlit"
)

func (c *Database) GetTeamMemberConnection(ctx context.Context) (authz.MemberConnection, error) {
	return c.conn.getConnection(ctx)
}

func (c *connector) AddTeamMember(ctx context.Context, m *domain.TeamMember) error {
	params := converters.TeamMemberToAddParams(m)
	if err := c.queries().AddTeamMember(ctx, params); err != nil {
		return c.memberErrorMapper(err)
	}
	return nil
}

func (c *connector) GetTeamMember(ctx context.Context, userID, teamID uuid.UUID) (*domain.TeamMember, error) {
	row, err := c.queries().GetTeamMember(ctx, gen.GetTeamMemberParams{
		UserID: userID.String(),
		TeamID: teamID.String(),
	})
	if err != nil {
		return nil, c.memberErrorMapper(err)
	}
	member, err := converters.TeamMemberFromGen(row)
	if err != nil {
		return nil, c.memberErrorMapper(err)
	}
	return member, nil
}

func (c *connector) ListTeamMembers(ctx context.Context, teamID uuid.UUID) ([]*domain.TeamMember, error) {
	rows, err := c.queries().ListTeamMembers(ctx, teamID.String())
	if err != nil {
		return nil, c.memberErrorMapper(err)
	}
	result, err := sqlit.Collect(sqlit.Slice(rows, converters.TeamMemberFromGen))
	if err != nil {
		return nil, c.memberErrorMapper(err)
	}
	return result, nil
}

func (c *connector) UpdateMemberRole(ctx context.Context, userID, teamID uuid.UUID, role valobjects.TeamRole) error {
	params := gen.UpdateMemberRoleParams{
		UserID: userID.String(),
		TeamID: teamID.String(),
		Role:   gen.NullTeamMembersRole{TeamMembersRole: gen.TeamMembersRole(role), Valid: true},
	}
	if err := c.queries().UpdateMemberRole(ctx, params); err != nil {
		return c.memberErrorMapper(err)
	}
	return nil
}

func (c *connector) RemoveTeamMember(ctx context.Context, userID, teamID uuid.UUID) error {
	params := gen.RemoveTeamMemberParams{
		UserID: userID.String(),
		TeamID: teamID.String(),
	}
	if err := c.queries().RemoveTeamMember(ctx, params); err != nil {
		return c.memberErrorMapper(err)
	}
	return nil
}

func (c *connector) memberErrorMapper(err error) error {
	return fromSQL(err, "team_member", c.log)
}
