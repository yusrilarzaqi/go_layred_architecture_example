package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmailExists  = errors.New("email already exists")
	ErrInvalidInput = errors.New("invalid input")
)

// UserServiceInterface defines the contract for user service
type UserServiceInterface interface {
	CreateUser(ctx context.Context, name, email string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(r UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) CreateUser(ctx context.Context, name, email string) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" || !strings.Contains(email, "@") {
		return User{}, ErrInvalidInput
	}

	if existing, err := s.repo.FindByEmail(ctx, email); err == nil && existing.ID != 0 {
		return User{}, ErrEmailExists
	} else if err != nil && err != ErrNotFound {
		return User{}, fmt.Errorf("repo error: %w", err)
	}

	u := User{
		Name:  name,
		Email: email,
	}
	saved, err := s.repo.Save(ctx, u)
	if err != nil {
		return User{}, fmt.Errorf("save faield: %w", err)
	}

	return saved, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (User, error) {
	return s.repo.FindByID(ctx, id)
}
