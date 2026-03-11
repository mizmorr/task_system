package domain

import (
	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	_ struct{}

	id           uuid.UUID
	email        valobjects.Email
	name         string
	passwordHash valobjects.PasswordHash
}

func NewUser(email, name, password string) (*User, error) {
	mail, err := valobjects.NewEmail(email)
	if err != nil {
		return nil, err
	}
	passwordHash, err := valobjects.NewPasswordHash(password)
	if err != nil {
		return nil, err
	}
	return &User{
		id:           uuid.New(),
		email:        mail,
		passwordHash: passwordHash,
		name:         name,
	}, nil
}

func NewUserFromRaw(id uuid.UUID, email, name, passwordHash string) *User {
	return &User{
		id:           id,
		email:        valobjects.Email(email),
		name:         name,
		passwordHash: valobjects.PasswordHash(passwordHash),
	}
}

func (u *User) ID() uuid.UUID {
	if u == nil {
		return uuid.Nil
	}
	return u.id
}

func (u *User) Email() string {
	if u == nil {
		return ""
	}
	return u.email.String()
}

func (u *User) Name() string {
	if u == nil {
		return ""
	}
	return u.name
}

func (u *User) PasswordHash() string {
	if u == nil {
		return ""
	}
	return u.passwordHash.String()
}

func (u *User) ChangeName(name string) {
	if u == nil {
		return
	}
	u.name = name
}

func (u *User) ChangeEmail(email string) error {
	mail, err := valobjects.NewEmail(email)
	if err != nil {
		return err
	}
	u.email = mail
	return nil
}

func (u *User) CheckPassword(plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash()), []byte(plain))
	return err == nil
}
