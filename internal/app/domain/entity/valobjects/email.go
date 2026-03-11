package valobjects

import (
	"errors"
	"strings"
)

type Email string

func NewEmail(v string) (Email, error) {
	if !strings.Contains(v, "@") {
		return "", errors.New("invalid email")
	}
	return Email(v), nil
}

func (e Email) String() string {
	return string(e)
}
