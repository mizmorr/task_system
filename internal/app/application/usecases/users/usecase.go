package users

import (
	"context"
	"errors"
	"log/slog"

	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type UseCase struct {
	db  Database
	jwt JWTProvider
	log *slog.Logger
}

func NewUseCase(db Database, jwt JWTProvider, log *slog.Logger) *UseCase {
	return &UseCase{db: db, jwt: jwt, log: log}
}

func (uc *UseCase) CreateUser(
	ctx context.Context,
	email,
	name,
	password string,
) (*domain.User, error) {
	conn, err := uc.db.GetUsersConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartUsersTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	existing, err := conn.GetUserByEmail(ctx, email)
	if existing != nil {
		return nil, domainerrors.New(domainerrors.CodeAlreadyExists, "user with this email already exists")
	}
	if err != nil {
		var de *domainerrors.DomainError
		if !errors.As(err, &de) || de.Code() != domainerrors.CodeNotFound {
			return nil, err
		}
	}

	user, err := domain.NewUser(email, name, password)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "create user", err)
	}
	if err := conn.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit transaction", err)
	}
	return user, nil
}

func (uc *UseCase) UpdateName(ctx context.Context, caller common.Caller, name string) (*domain.User, error) {
	conn, err := uc.db.GetUsersConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	conn, f, err := conn.StartUsersTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	user, err := conn.GetUser(ctx, caller.UserID)
	if err != nil {
		return nil, err
	}
	user.ChangeName(name)
	if err := conn.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit transaction", err)
	}
	return user, nil
}

func (uc *UseCase) UpdateEmail(ctx context.Context, caller common.Caller, email string) (*domain.User, error) {
	conn, err := uc.db.GetUsersConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	conn, f, err := conn.StartUsersTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "rollback failed", slog.String("error", err.Error()))
		}
	}()

	existing, err := conn.GetUserByEmail(ctx, email)
	if existing != nil {
		return nil, domainerrors.New(domainerrors.CodeAlreadyExists, "email already in use")
	}
	if err != nil {
		var de *domainerrors.DomainError
		if !errors.As(err, &de) || de.Code() != domainerrors.CodeNotFound {
			return nil, err
		}
	}

	user, err := conn.GetUser(ctx, caller.UserID)
	if err != nil {
		return nil, err
	}
	if err := user.ChangeEmail(email); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "invalid email", err)
	}
	if err := conn.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit transaction", err)
	}
	return user, nil
}

func (uc *UseCase) Login(
	ctx context.Context,
	email string,
	password string,
) (accessToken string, err error) {
	conn, err := uc.db.GetUsersConnection(ctx)
	if err != nil {
		return "", domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	user, err := conn.GetUserByEmail(ctx, email)
	if err != nil {
		return "", domainerrors.New(domainerrors.CodeUnauthenticated, "invalid credentials")
	}

	if !user.CheckPassword(password) {
		return "", domainerrors.New(domainerrors.CodeUnauthenticated, "invalid credentials")
	}

	token, err := uc.jwt.Sign(user.ID(), user.Email())
	if err != nil {
		return "", domainerrors.Wrap(domainerrors.CodeInternal, "sign token", err)
	}

	return token, nil
}
