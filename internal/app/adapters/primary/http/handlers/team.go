package handlers

import (
	"context"

	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/converters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	gen "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// ── CreateTeam ────────────────────────────────────────────────────────────────

// CreateTeam implements createTeam operation.
//
// POST /api/v1/teams
func (h Handlers) CreateTeam(ctx context.Context, req *gen.TeamCreate) (gen.CreateTeamRes, error) {
	caller, _ := common.GetCaller(ctx)
	team, err := h.svc.Teams.CreateTeam(ctx, caller, req.Name, req.Description.Or(""))
	if err != nil {
		return nil, err
	}
	r := converters.Team(team)
	return &r, nil
}

// ── GetTeam ───────────────────────────────────────────────────────────────────

// GetTeam implements getTeam operation.
//
// GET /api/v1/teams/{id}
func (h Handlers) GetTeam(ctx context.Context, params gen.GetTeamParams) (gen.GetTeamRes, error) {
	team, err := h.svc.Teams.GetTeam(ctx, params.ID)
	if err != nil {
		return nil, err
	}
	r := converters.Team(team)
	return &r, nil
}

// ── ListMyTeams ───────────────────────────────────────────────────────────────

// ListMyTeams implements listMyTeams operation.
//
// GET /api/v1/teams
func (h Handlers) ListMyTeams(ctx context.Context, params gen.ListMyTeamsParams) (gen.ListMyTeamsRes, error) {
	caller, _ := common.GetCaller(ctx)

	limit := params.Limit.Or(20)
	offset := params.Offset.Or(0)
	//nolint:gosec
	f := filters.TeamsFilters{
		BaseFilters: filters.BaseFilters{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	}

	teams, err := h.svc.Teams.ListTeamsByUser(ctx, caller, f)
	if err != nil {
		return nil, err
	}

	items := make([]gen.TeamResponse, 0, len(teams.Items))
	for _, t := range teams.Items {
		items = append(items, converters.Team(t))
	}

	return &gen.TeamListResponse{
		Total:   int(teams.Total),
		Limit:   int(limit),
		Offset:  int(offset),
		HasMore: int64(offset)+int64(limit) < teams.Total,
		Items:   items,
	}, nil
}

// ── UpdateTeam ────────────────────────────────────────────────────────────────

// UpdateTeam implements updateTeam operation.
//
// PUT /api/v1/teams/{id}
func (h Handlers) UpdateTeam(ctx context.Context, req *gen.TeamUpdate, params gen.UpdateTeamParams) (gen.UpdateTeamRes, error) {
	caller, _ := common.GetCaller(ctx)
	team, err := h.svc.Teams.UpdateTeam(ctx, caller, params.ID, req.Name.Or(""), req.Description.Or(""))
	if err != nil {
		return nil, err
	}
	r := converters.Team(team)
	return &r, nil
}

// ── DeleteTeam ────────────────────────────────────────────────────────────────

// DeleteTeam implements deleteTeam operation.
//
// DELETE /api/v1/teams/{id}
func (h Handlers) DeleteTeam(ctx context.Context, params gen.DeleteTeamParams) (gen.DeleteTeamRes, error) {
	caller, _ := common.GetCaller(ctx)
	if err := h.svc.Teams.DeleteTeam(ctx, caller, params.ID); err != nil {
		return nil, err
	}
	return &gen.DeleteTeamNoContent{}, nil
}

// ── InviteTeamMember ──────────────────────────────────────────────────────────

// InviteTeamMember implements inviteTeamMember operation.
//
// POST /api/v1/teams/{id}/invite
func (h Handlers) InviteTeamMember(ctx context.Context, req *gen.InviteRequest, params gen.InviteTeamMemberParams) (gen.InviteTeamMemberRes, error) {
	caller, _ := common.GetCaller(ctx)
	member, err := h.svc.Teams.AddMember(ctx, caller, params.ID, req.UserID, valobjects.TeamRole(req.Role))
	if err != nil {
		return nil, err
	}
	r := converters.TeamMember(member)
	return &r, nil
}

// ── ExcludeTeamMember ─────────────────────────────────────────────────────────

// ExcludeTeamMember implements excludeTeamMember operation.
//
// POST /api/v1/teams/{id}/exclude
func (h Handlers) ExcludeTeamMember(ctx context.Context, req *gen.ExcludeRequest, params gen.ExcludeTeamMemberParams) (gen.ExcludeTeamMemberRes, error) {
	caller, ok := common.GetCaller(ctx)
	if !ok {
		return nil, domainerrors.New(domainerrors.CodeUnauthenticated, "authentication required")
	}
	if err := h.svc.Teams.RemoveMember(ctx, caller, params.ID, req.UserID); err != nil {
		return nil, err
	}
	return &gen.SuccessResponse{Message: "member removed"}, nil
}
