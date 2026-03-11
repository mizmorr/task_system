package analytics

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
)

type Database interface {
	GetAnalyticsConnection(ctx context.Context) (Connection, error)
}

type Connection interface {
	Close()
	GetTeamStats(ctx context.Context, teamID uuid.UUID) (*domain.TeamStats, error)
	GetTeamLeaderboard(ctx context.Context, teamID uuid.UUID) ([]*domain.LeaderboardEntry, error)
}
