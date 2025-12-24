package main

import (
	"context"
	"testing"
)

type mockRepo struct {
	users  map[int64]User
	nextID int64

	findByEmailErr error
	saveErr        error
	findByIDErr    error
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		users:  make(map[int64]User),
		nextID: 0,
	}
}

func (m *mockRepo) Save(ctx context.Context, u User) (User, error) {
	if m.saveErr != nil {
		return User{}, m.saveErr
	}
	if u.ID == 0 {
		m.nextID++
		u.ID = m.nextID
	}
	m.users[u.ID] = u
	return u, nil
}

func (m *mockRepo) FindByID(ctx context.Context, id int64) (User, error) {
	if m.findByIDErr != nil {
		return User{}, m.findByIDErr
	}
	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (m *mockRepo) FindByEmail(ctx context.Context, email string) (User, error) {
	if m.findByEmailErr != nil {
		return User{}, m.findByEmailErr
	}
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}

func TestCreateUser_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)

	user, err := svc.CreateUser(context.Background(), "Budi", "budi@example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.ID == 0 {
		t.Fatalf("expected assigned ID, got 0")
	}
	if user.Name != "Budi" || user.Email != "budi@example.com" {
		t.Fatalf("unexpected user data: %#v", user)
	}
}

func TestCreateUser_InvalidInput(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)

	tests := []struct {
		name  string
		input func() (string, string)
	}{
		{"empty name", func() (string, string) { return "", "a@b.com" }},
		{"empty email", func() (string, string) { return "A", "" }},
		{"invalid email", func() (string, string) { return "A", "not-an-email" }},
	}

	for _, tc := range tests {
		name := tc.name
		t.Run(name, func(t *testing.T) {
			n, e := tc.input()
			_, err := svc.CreateUser(context.Background(), n, e)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", name)
			}
			if err != ErrInvalidInput {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateUser_EmailExists(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)

	// create an existing user
	_, err := svc.CreateUser(context.Background(), "Satu", "same@example.com")
	if err != nil {
		t.Fatalf("setup CreateUser failed: %v", err)
	}

	// attempt to create with same email
	_, err = svc.CreateUser(context.Background(), "Dua", "same@example.com")
	if err == nil {
		t.Fatalf("expected error when email exists, got nil")
	}
	if err != ErrEmailExists {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}
}

func TestGetUserByID_SuccessAndNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewUserService(repo)

	created, err := svc.CreateUser(context.Background(), "C", "c@example.com")
	if err != nil {
		t.Fatalf("setup CreateUser failed: %v", err)
	}

	// success
	got, err := svc.GetUserByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.ID != created.ID || got.Email != created.Email {
		t.Fatalf("unexpected user returned: %#v", got)
	}

	// not found
	_, err = svc.GetUserByID(context.Background(), created.ID+999)
	if err == nil {
		t.Fatalf("expected not found error, got nil")
	}
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
