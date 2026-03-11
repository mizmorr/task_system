package mysql

import (
	"context"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/application/usecases/users"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

func (db *Database) GetUsersConnection(ctx context.Context) (users.Connection, error) {
	return db.conn.getConnection(ctx)
}

func (c *connector) StartUsersTransaction(ctx context.Context) (users.Connection, common.Finalizer, error) {
	return c.startTransaction(ctx)
}

var _ users.Connection = (*connector)(nil)

func (c *connector) CreateUser(
	ctx context.Context,
	user *domain.User,
) error {
	params := converters.UserToCreateParams(user)
	err := c.queries().CreateUser(
		ctx,
		params,
	)
	if err != nil {
		return c.userErrorMapper(err)
	}
	return nil
}

func (c *connector) UpdateUser(
	ctx context.Context,
	user *domain.User,
) error {
	params := converters.UserToUpdateParams(user)
	err := c.queries().UpdateUser(
		ctx,
		params,
	)
	if err != nil {
		return c.userErrorMapper(err)
	}
	return nil
}

func (c *connector) GetUser(
	ctx context.Context,
	id uuid.UUID,
) (*domain.User, error) {
	row, err := c.queries().GetUserByID(
		ctx,
		id.String(),
	)
	if err != nil {
		return nil, c.userErrorMapper(err)
	}
	user, err := converters.UserFromGen(row)
	if err != nil {
		return nil, c.userErrorMapper(err)
	}
	return user, nil
}

func (c *connector) DeleteUser(
	ctx context.Context,
	id uuid.UUID,
) error {
	err := c.queries().DeleteUser(
		ctx,
		id.String(),
	)
	if err != nil {
		return c.userErrorMapper(err)
	}
	return nil
}

func (c *connector) GetUserByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	row, err := c.queries().GetUserByEmail(
		ctx,
		email,
	)
	if err != nil {
		return nil, c.userErrorMapper(err)
	}
	user, err := converters.UserFromGen(row)
	if err != nil {
		return nil, c.userErrorMapper(err)
	}
	return user, nil
}

func (c *connector) userErrorMapper(err error) error {
	return fromSQL(err, "user", c.log)
}
