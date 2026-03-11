package handlers

import (
	"context"

	"github.com/mizmorr/task_system/internal/app/adapters/primary/http/converters"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	gen "github.com/mizmorr/task_system/internal/httpapi"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// Register implements register operation.
//
// POST /api/v1/register
func (h Handlers) Register(ctx context.Context, req *gen.RegisterRequest) (r gen.RegisterRes, _ error) {
	user, err := h.svc.Users.CreateUser(ctx, req.Email, req.Name, req.Password)
	if err != nil {
		return r, err
	}
	resp := converters.User(user)
	return &resp, nil
}

// Login implements login operation.
//
// POST /api/v1/login
func (h Handlers) Login(ctx context.Context, req *gen.LoginRequest) (gen.LoginRes, error) {
	token, err := h.svc.Users.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	return &gen.LoginResponse{Token: token}, nil
}

// UpdateName updates the caller's display name.
func (h Handlers) UpdateName(ctx context.Context, name string) (*gen.UserResponse, error) {
	caller, ok := common.GetCaller(ctx)
	if !ok {
		return nil, domainerrors.New(domainerrors.CodeUnauthenticated, "authentication required")
	}
	user, err := h.svc.Users.UpdateName(ctx, caller, name)
	if err != nil {
		return nil, err
	}
	resp := converters.User(user)
	return &resp, nil
}

// UpdateEmail updates the caller's email address.
func (h Handlers) UpdateEmail(ctx context.Context, email string) (*gen.UserResponse, error) {
	caller, ok := common.GetCaller(ctx)
	if !ok {
		return nil, domainerrors.New(domainerrors.CodeUnauthenticated, "authentication required")
	}
	user, err := h.svc.Users.UpdateEmail(ctx, caller, email)
	if err != nil {
		return nil, err
	}
	resp := converters.User(user)
	return &resp, nil
}
