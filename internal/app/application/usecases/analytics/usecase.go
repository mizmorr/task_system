package analytics

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type UseCase struct {
	db    Database
	authz authz.Authorizer
	log   *slog.Logger
}

func NewUseCase(db Database, authz authz.Authorizer, log *slog.Logger) *UseCase {
	return &UseCase{db: db, authz: authz, log: log}
}

// GetTeamStats — member count + tasks done за последние 7 дней (admin only).
func (uc *UseCase) GetTeamStats(ctx context.Context, caller common.Caller, teamID uuid.UUID) (*domain.TeamStats, error) {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleAdmin); err != nil {
		return nil, err
	}

	conn, err := uc.db.GetAnalyticsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.GetTeamStats(ctx, teamID)
}

// GetTeamLeaderboard — top-3 task creators за последний месяц (admin only).
func (uc *UseCase) GetTeamLeaderboard(ctx context.Context, caller common.Caller, teamID uuid.UUID) ([]*domain.LeaderboardEntry, error) {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleAdmin); err != nil {
		return nil, err
	}

	conn, err := uc.db.GetAnalyticsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.GetTeamLeaderboard(ctx, teamID)
}
