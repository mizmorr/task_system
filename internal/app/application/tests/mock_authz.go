package tests

import (
	"context"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/stretchr/testify/mock"
)

var _ authz.Authorizer = (*MockAuthz)(nil)

type MockAuthz struct {
	mock.Mock
}

func (m *MockAuthz) RequireTeamRole(ctx context.Context, callerID, teamID uuid.UUID, minRole valobjects.TeamRole) error {
	return m.Called(ctx, callerID, teamID, minRole).Error(0)
}

func (m *MockAuthz) RequireOwnerOrRole(ctx context.Context, callerID, ownerID, teamID uuid.UUID, minRole valobjects.TeamRole) error {
	return m.Called(ctx, callerID, ownerID, teamID, minRole).Error(0)
}
