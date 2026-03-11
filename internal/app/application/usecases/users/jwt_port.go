package users

import "github.com/google/uuid"

type JWTProvider interface {
	Sign(userID uuid.UUID, email string) (token string, err error)
	Verify(token string) (userID uuid.UUID, err error)
}
