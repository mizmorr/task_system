package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/application/usecases/analytics"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

var _ analytics.Connection = (*connector)(nil)
var _ analytics.Database = (*Database)(nil)

func (db *Database) GetAnalyticsConnection(ctx context.Context) (analytics.Connection, error) {
	return db.conn.getConnection(ctx)
}

func (c *connector) GetTeamStats(ctx context.Context, teamID uuid.UUID) (*domain.TeamStats, error) {
	row, err := c.queries().TeamStatsByID(ctx, teamID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainerrors.New(domainerrors.CodeNotFound, "team not found")
		}
		return nil, fromSQL(err, "team stats", c.log)
	}
	return converters.TeamStatsFromGen(row)
}

func (c *connector) GetTeamLeaderboard(ctx context.Context, teamID uuid.UUID) ([]*domain.LeaderboardEntry, error) {
	rows, err := c.queries().TopCreatorsByTeam(ctx, teamID.String())
	if err != nil {
		return nil, fromSQL(err, "leaderboard", c.log)
	}
	entries := make([]*domain.LeaderboardEntry, 0, len(rows))
	for i, row := range rows {
		entry, err := converters.LeaderboardEntryFromGen(i+1, row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
