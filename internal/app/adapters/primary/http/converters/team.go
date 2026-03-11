package converters

import (
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	gen "github.com/mizmorr/task_system/internal/httpapi"
)

// Team converts a domain.Team to the OAS TeamResponse.
func Team(t *domain.Team) gen.TeamResponse {
	resp := gen.TeamResponse{
		ID:          t.ID(),
		Name:        t.Name(),
		CreatedBy:   t.CreatedBy(),
		CreatedAt:   t.CreatedAt(),
		UpdatedAt:   t.UpdatedAt(),
		Description: Opt(t.Description(), gen.NewOptNilString),
	}

	return resp
}

// TeamMember converts a domain.TeamMember to the OAS TeamMemberResponse.
func TeamMember(m *domain.TeamMember) gen.TeamMemberResponse {
	return gen.TeamMemberResponse{
		UserID:   m.UserID(),
		TeamID:   m.TeamID(),
		Role:     gen.TeamRole(m.Role()),
		JoinedAt: m.JoinedAt(),
	}
}
