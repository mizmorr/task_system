package valobjects

import (
	"errors"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

type PasswordHash string

// Требования корпоративного пароля:
// - минимум 8 символов
// - хотя бы одна заглавная буква
// - хотя бы одна строчная буква
// - хотя бы одна цифра
// - хотя бы один спецсимвол (!@#$%^&* и т.д.)

var (
	errPasswordTooShort  = errors.New("password must be at least 8 characters long")
	errPasswordNoUpper   = errors.New("password must contain at least one uppercase letter")
	errPasswordNoLower   = errors.New("password must contain at least one lowercase letter")
	errPasswordNoDigit   = errors.New("password must contain at least one digit")
	errPasswordNoSpecial = errors.New("password must contain at least one special character")
)

func NewPasswordHash(password string) (PasswordHash, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return PasswordHash(hash), nil
}

func (h PasswordHash) String() string {
	return string(h)
}

// Compare — сравнивает открытый пароль с хешем
func (h PasswordHash) Compare(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(h), []byte(password))
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return errPasswordTooShort
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errPasswordNoUpper
	}
	if !hasLower {
		return errPasswordNoLower
	}
	if !hasDigit {
		return errPasswordNoDigit
	}
	if !hasSpecial {
		return errPasswordNoSpecial
	}

	return nil
}
