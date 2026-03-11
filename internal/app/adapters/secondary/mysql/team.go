package mysql

import (
	"context"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	"github.com/mizmorr/task_system/internal/app/application/usecases/teams"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
	"github.com/mizmorr/task_system/internal/pkg/sqlit"
)

func (db *Database) GetTeamsConnection(ctx context.Context) (teams.Connection, error) {
	return db.conn.getConnection(ctx)
}

func (c *connector) StartTeamsTransaction(ctx context.Context) (teams.Connection, common.Finalizer, error) {
	return c.startTransaction(ctx)
}

var _ teams.Connection = (*connector)(nil)

func (c *connector) CreateTeam(ctx context.Context, team *domain.Team) error {
	params := converters.TeamToCreateParams(team)
	if err := c.queries().CreateTeam(ctx, params); err != nil {
		return c.teamErrorMapper(err)
	}
	return nil
}

func (c *connector) GetTeamByID(ctx context.Context, id uuid.UUID) (*domain.Team, error) {
	row, err := c.queries().GetTeamByID(ctx, id.String())
	if err != nil {
		return nil, c.teamErrorMapper(err)
	}
	team, err := converters.TeamFromGen(row)
	if err != nil {
		return nil, c.teamErrorMapper(err)
	}
	return team, nil
}

func (c *connector) ListTeamsByUser(ctx context.Context, userID uuid.UUID, f filters.TeamsFilters) (common.Paginated[[]*domain.Team], error) {
	var dummy common.Paginated[[]*domain.Team]
	total, err := c.queries().CountTeamsByUser(ctx, userID.String())
	if err != nil {
		return dummy, c.teamErrorMapper(err)
	}
	if total == 0 {
		return dummy, domainerrors.New(domainerrors.CodeNotFound, "teams not found")
	}
	rows, err := c.queries().ListTeamsByUser(ctx, gen.ListTeamsByUserParams{
		UserID: userID.String(),
		Limit:  f.Limit,
		Offset: f.Offset,
	})
	if err != nil {
		return dummy, c.teamErrorMapper(err)
	}
	result, err := sqlit.Collect(sqlit.Slice(rows, converters.TeamFromGen))
	if err != nil {
		return dummy, c.teamErrorMapper(err)
	}
	return common.NewPaginated(result, total, f.Limit, f.Offset), nil
}

func (c *connector) UpdateTeam(ctx context.Context, team *domain.Team) error {
	params := converters.TeamToUpdateParams(team)
	if err := c.queries().UpdateTeam(ctx, params); err != nil {
		return c.teamErrorMapper(err)
	}
	return nil
}

func (c *connector) DeleteTeam(ctx context.Context, id uuid.UUID) error {
	if err := c.queries().DeleteTeam(ctx, id.String()); err != nil {
		return c.teamErrorMapper(err)
	}
	return nil
}

func (c *connector) teamErrorMapper(err error) error {
	return fromSQL(err, "team", c.log)
}
