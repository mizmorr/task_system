package converters

import (
	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

func UserFromGen(row gen.User) (*domain.User, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "invalid user uuid in db", err)
	}
	return domain.NewUserFromRaw(id, row.Email, row.Name, row.PasswordHash), nil
}

func UserToCreateParams(user *domain.User) gen.CreateUserParams {
	return gen.CreateUserParams{
		ID:           user.ID().String(),
		Email:        user.Email(),
		Name:         user.Name(),
		PasswordHash: user.PasswordHash(),
	}
}

func UserToUpdateParams(user *domain.User) gen.UpdateUserParams {
	return gen.UpdateUserParams{
		ID:    user.ID().String(),
		Name:  user.Name(),
		Email: user.Email(),
	}
}
