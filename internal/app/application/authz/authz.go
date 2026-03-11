package authz

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

// Authorizer — интерфейс для мокирования в тестах.
type Authorizer interface {
	RequireTeamRole(ctx context.Context, callerID, teamID uuid.UUID, minRole valobjects.TeamRole) error
	RequireOwnerOrRole(ctx context.Context, callerID, ownerID, teamID uuid.UUID, minRole valobjects.TeamRole) error
}

type MemberRepository interface {
	GetTeamMemberConnection(ctx context.Context) (MemberConnection, error)
}

type MemberConnection interface {
	GetTeamMember(ctx context.Context, userID, teamID uuid.UUID) (*domain.TeamMember, error)

	Close()
}

type Service struct {
	repo MemberRepository
}

func New(repo MemberRepository) *Service {
	return &Service{repo: repo}
}

var _ Authorizer = (*Service)(nil)

func (s *Service) RequireTeamRole(ctx context.Context, callerID, teamID uuid.UUID, minRole valobjects.TeamRole) error {
	conn, err := s.repo.GetTeamMemberConnection(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	member, err := conn.GetTeamMember(ctx, callerID, teamID)
	if err != nil {
		return domainerrors.New(domainerrors.CodeForbidden, "not a team member")
	}
	if !member.Role().AtLeast(minRole) {
		return domainerrors.New(domainerrors.CodeForbidden, "insufficient role")
	}
	return nil
}

// RequireOwnerOrRole проверяет что caller — владелец ресурса ИЛИ имеет роль >= minRole в команде.
func (s *Service) RequireOwnerOrRole(ctx context.Context, callerID, ownerID, teamID uuid.UUID, minRole valobjects.TeamRole) error {
	if callerID == ownerID {
		return nil
	}
	return s.RequireTeamRole(ctx, callerID, teamID, minRole)
}
