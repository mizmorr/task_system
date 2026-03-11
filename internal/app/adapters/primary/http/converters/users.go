package converters

import (
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	gen "github.com/mizmorr/task_system/internal/httpapi"
)

// User converts a domain.User to the OAS UserResponse.
func User(u *domain.User) gen.UserResponse {
	return gen.UserResponse{
		ID:    u.ID(),
		Email: u.Email(),
		Name:  u.Name(),
	}
}
