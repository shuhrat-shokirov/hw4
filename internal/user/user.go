package user

import (
	"errors"
	"strings"
)

var (
	ErrInvalidEmail    = errors.New("email пустой или без @")
	ErrWeakPassword    = errors.New("пароль короче 8 символов")
	ErrInvalidAge      = errors.New("возраст должен быть от 18 до 120")
	ErrInvalidUsername = errors.New("username должен быть 3-20 символов")
)

type User struct {
	Email    string
	Password string
	Age      int
	Username string
}

func (u *User) Validate() error {
	var errs []error
	if u.Email == "" || !strings.Contains(u.Email, "@") {
		return ErrInvalidEmail
	}
	if len(u.Password) < 8 {
		return ErrWeakPassword
	}
	if u.Age < 18 || u.Age > 120 {
		return ErrInvalidAge
	}
	if len(u.Username) < 3 || len(u.Username) > 20 {
		return ErrInvalidUsername
	}
	return errors.Join(errs...)
}
func Chunk[T any](xs []T, size int) [][]T {
	var chunk [][]T
	for i := 0; i < len(xs); i += size {
		end := i + size
		if end > len(xs) {
			end = len(xs)
		}
		chunk = append(chunk, xs[i:end])
	}
	return chunk
}
func Contains[T comparable](xs []T, v T) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
