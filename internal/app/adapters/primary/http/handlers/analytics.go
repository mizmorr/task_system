package handlers

import (
	"context"

	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	gen "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// GetTeamStats implements getTeamStats operation.
//
// Team stats — member count + tasks done last 7 days (admin only).
//
// GET /api/v1/teams/{id}/stats
func (h Handlers) GetTeamStats(ctx context.Context, params gen.GetTeamStatsParams) (gen.GetTeamStatsRes, error) {
	caller, ok := common.GetCaller(ctx)
	if !ok {
		return nil, domainerrors.New(domainerrors.CodeUnauthenticated, "authentication required")
	}

	stats, err := h.svc.Analytics.GetTeamStats(ctx, caller, params.ID)
	if err != nil {
		return nil, err
	}

	return &gen.TeamStats{
		TeamID:        stats.TeamID,
		TeamName:      stats.TeamName,
		MemberCount:   int(stats.MemberCount),
		DoneLast7Days: int(stats.DoneLast7Days),
	}, nil
}

// GetTeamLeaderboard implements getTeamLeaderboard operation.
//
// Top-3 task creators per team for the last month (admin only).
//
// GET /api/v1/teams/{id}/leaderboard
func (h Handlers) GetTeamLeaderboard(ctx context.Context, params gen.GetTeamLeaderboardParams) (gen.GetTeamLeaderboardRes, error) {
	caller, ok := common.GetCaller(ctx)
	if !ok {
		return nil, domainerrors.New(domainerrors.CodeUnauthenticated, "authentication required")
	}

	entries, err := h.svc.Analytics.GetTeamLeaderboard(ctx, caller, params.ID)
	if err != nil {
		return nil, err
	}

	result := make(gen.GetTeamLeaderboardOKApplicationJSON, 0, len(entries))
	for _, e := range entries {
		result = append(result, gen.LeaderboardEntry{
			Rank:         e.Rank,
			UserID:       e.UserID,
			UserName:     e.UserName,
			TasksCreated: int(e.TasksCreated),
		})
	}
	return &result, nil
}
