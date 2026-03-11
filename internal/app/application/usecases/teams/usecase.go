package teams

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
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

// ── Create ────────────────────────────────────────────────────

func (uc *UseCase) CreateTeam(ctx context.Context, caller common.Caller, name, description string) (*domain.Team, error) {
	team, err := domain.NewTeam(name, description, caller.UserID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "create team", err)
	}

	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()
	if err := conn.CreateTeam(ctx, team); err != nil {
		return nil, err
	}

	// Создатель автоматически становится admin
	member := domain.NewTeamMember(caller.UserID, team.ID(), valobjects.TeamRoleAdmin)
	if err := conn.AddTeamMember(ctx, member); err != nil {
		return nil, err
	}

	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return team, nil
}

// ── Get ───────────────────────────────────────────────────────

func (uc *UseCase) GetTeam(ctx context.Context, id uuid.UUID) (*domain.Team, error) {
	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.GetTeamByID(ctx, id)
}

// ── List ──────────────────────────────────────────────────────

func (uc *UseCase) ListTeamsByUser(ctx context.Context, caller common.Caller, f filters.TeamsFilters) (common.Paginated[[]*domain.Team], error) {
	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return common.Paginated[[]*domain.Team]{}, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.ListTeamsByUser(ctx, caller.UserID, f)
}

// ── Update ────────────────────────────────────────────────────

func (uc *UseCase) UpdateTeam(
	ctx context.Context,
	caller common.Caller,
	teamID uuid.UUID,
	name, description string,
) (*domain.Team, error) {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleManager); err != nil {
		return nil, err
	}

	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	team, err := conn.GetTeamByID(ctx, teamID)
	if err != nil {
		return nil, err
	}

	if name != "" {
		if err := team.UpdateName(name); err != nil {
			return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "invalid team name", err)
		}
	}
	team.UpdateDescription(description)

	if err := conn.UpdateTeam(ctx, team); err != nil {
		return nil, err
	}

	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return team, nil
}

// ── Delete ────────────────────────────────────────────────────

func (uc *UseCase) DeleteTeam(ctx context.Context, caller common.Caller, teamID uuid.UUID) error {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleAdmin); err != nil {
		return err
	}

	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	if err := conn.DeleteTeam(ctx, teamID); err != nil {
		return err
	}

	if _, err := f.Commit(ctx); err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return nil
}

// ── Members ───────────────────────────────────────────────────

func (uc *UseCase) AddMember(
	ctx context.Context,
	caller common.Caller,
	teamID, userID uuid.UUID,
	role valobjects.TeamRole,
) (*domain.TeamMember, error) {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleManager); err != nil {
		return nil, err
	}

	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	member := domain.NewTeamMember(userID, teamID, role)
	if err := conn.AddTeamMember(ctx, member); err != nil {
		return nil, err
	}

	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return member, nil
}

func (uc *UseCase) GetMember(ctx context.Context, teamID, userID uuid.UUID) (*domain.TeamMember, error) {
	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.GetTeamMember(ctx, userID, teamID)
}

func (uc *UseCase) ListMembers(ctx context.Context, teamID uuid.UUID) ([]*domain.TeamMember, error) {
	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	return conn.ListTeamMembers(ctx, teamID)
}

func (uc *UseCase) UpdateMemberRole(
	ctx context.Context,
	caller common.Caller,
	teamID, userID uuid.UUID,
	role valobjects.TeamRole,
) error {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleAdmin); err != nil {
		return err
	}
	// Нельзя изменить роль самому себе
	if caller.UserID == userID {
		return domainerrors.New(domainerrors.CodeForbidden, "cannot change your own role")
	}

	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	if err := conn.UpdateMemberRole(ctx, userID, teamID, role); err != nil {
		return err
	}

	if _, err := f.Commit(ctx); err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return nil
}

func (uc *UseCase) RemoveMember(ctx context.Context, caller common.Caller, teamID, userID uuid.UUID) error {
	conn, err := uc.db.GetTeamsConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTeamsTransaction(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	// Можно выйти самому или удалить другого (если manager+)
	if caller.UserID != userID {
		if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleManager); err != nil {
			return err
		}
	}
	if err := conn.RemoveTeamMember(ctx, userID, teamID); err != nil {
		return err
	}

	if _, err := f.Commit(ctx); err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	return nil
}
