package converters

import (
	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

func TeamStatsFromGen(row gen.TeamStatsByIDRow) (*domain.TeamStats, error) {
	teamID, err := uuid.Parse(row.TeamID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid team_id uuid in db", err)
	}
	return &domain.TeamStats{
		TeamID:        teamID,
		TeamName:      row.TeamName,
		MemberCount:   row.MemberCount,
		DoneLast7Days: row.DoneLast7Days,
	}, nil
}

func LeaderboardEntryFromGen(rank int, row gen.TopCreatorsByTeamRow) (*domain.LeaderboardEntry, error) {
	userID, err := uuid.Parse(row.UserID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid user_id uuid in db", err)
	}
	return &domain.LeaderboardEntry{
		Rank:         rank,
		UserID:       userID,
		UserName:     row.UserName,
		TasksCreated: row.TasksCreated,
	}, nil
}
