package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type UserRepository interface {
	Save(ctx context.Context, u User) (User, error)
	FindByID(ctx context.Context, id int64) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
}

var ErrNotFound = errors.New("not found")

type InMemoryUserRepository struct {
	mu     sync.Mutex
	store  map[int64]User
	nextID int64
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		store:  make(map[int64]User),
		nextID: 1,
	}
}

func (r *InMemoryUserRepository) Save(ctx context.Context, u User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u.ID == 0 {
		u.ID = r.nextID
		r.nextID++
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	r.store[u.ID] = u
	return u, nil
}

func (r *InMemoryUserRepository) FindByID(ctx context.Context, id int64) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.store[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (r *InMemoryUserRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.store {
		if u.Email == email {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}
