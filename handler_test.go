package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// MockUserService for testing
type MockUserService struct {
	users     map[int64]User
	nextID    int64
	createErr error
	getErr    error
	getUser   User
}

func NewMockUserService() *MockUserService {
	return &MockUserService{
		users:  make(map[int64]User),
		nextID: 1,
	}
}

func (m *MockUserService) CreateUser(ctx context.Context, name, email string) (User, error) {
	if m.createErr != nil {
		return User{}, m.createErr
	}

	user := User{
		ID:        m.nextID,
		Name:      name,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}
	m.users[m.nextID] = user
	m.nextID++
	return user, nil
}

func (m *MockUserService) GetUserByID(ctx context.Context, id int64) (User, error) {
	if m.getErr != nil {
		return User{}, m.getErr
	}

	if user, ok := m.users[id]; ok {
		return user, nil
	}
	return User{}, ErrNotFound
}

func TestNewUserHandler(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	if handler == nil {
		t.Fatal("handler should not be nil")
	}

	if handler.svc != svc {
		t.Error("service not properly assigned")
	}
}

func TestUsers_Post_Success(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	body := `{"name":"John Doe","email":"john@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Error("expected content-type application/json")
	}

	var userResp UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if userResp.Name != "John Doe" || userResp.Email != "john@example.com" {
		t.Errorf("unexpected user data: %+v", userResp)
	}
}

func TestUsers_Post_InvalidJSON(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	body := `{"name":"John Doe","email":`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestUsers_Post_InvalidInput(t *testing.T) {
	svc := NewMockUserService()
	svc.createErr = ErrInvalidInput
	handler := NewUserHandler(svc)

	body := `{"name":"","email":"invalid"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestUsers_Post_EmailExists(t *testing.T) {
	svc := NewMockUserService()
	svc.createErr = ErrEmailExists
	handler := NewUserHandler(svc)

	body := `{"name":"John Doe","email":"john@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
	}
}

func TestUsers_Post_InternalError(t *testing.T) {
	svc := NewMockUserService()
	svc.createErr = errors.New("internal error")
	handler := NewUserHandler(svc)

	body := `{"name":"John Doe","email":"john@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, resp.StatusCode)
	}
}

func TestUsers_MethodNotAllowed(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.Users(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, resp.StatusCode)
	}
}

func TestUserByID_Success(t *testing.T) {
	svc := NewMockUserService()
	// Create a user first
	user, _ := svc.CreateUser(context.Background(), "John Doe", "john@example.com")
	svc.getUser = user

	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()

	handler.UserByID(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Error("expected content-type application/json")
	}

	var userResp UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if userResp.ID != 1 || userResp.Name != "John Doe" || userResp.Email != "john@example.com" {
		t.Errorf("unexpected user data: %+v", userResp)
	}
}

func TestUserByID_NotFound(t *testing.T) {
	svc := NewMockUserService()
	svc.getErr = ErrNotFound

	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()

	handler.UserByID(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestUserByID_InternalError(t *testing.T) {
	svc := NewMockUserService()
	svc.getErr = errors.New("internal error")

	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()

	handler.UserByID(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, resp.StatusCode)
	}
}

func TestUserByID_InvalidID(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	testCases := []struct {
		path       string
		wantStatus int
	}{
		{"/users/abc", http.StatusBadRequest},
		{"/users/", http.StatusBadRequest},
		{"/users/1.5", http.StatusBadRequest},
		{"/users/-1", http.StatusNotFound}, // Negative ID is valid but not found
	}

	for _, tc := range testCases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		w := httptest.NewRecorder()

		handler.UserByID(w, req)

		resp := w.Result()
		resp.Body.Close()

		if resp.StatusCode != tc.wantStatus {
			t.Errorf("path %s: expected status %d, got %d", tc.path, tc.wantStatus, resp.StatusCode)
		}
	}
}

func TestUserByID_MethodNotAllowed(t *testing.T) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/users/1", nil)
	w := httptest.NewRecorder()

	handler.UserByID(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, resp.StatusCode)
	}
}

func TestCreateUser_Integration(t *testing.T) {
	// Test the actual createUser method directly
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	body := `{"name":"Jane Doe","email":"jane@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.createUser(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var userResp UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if userResp.Name != "Jane Doe" || userResp.Email != "jane@example.com" {
		t.Errorf("unexpected user data: %+v", userResp)
	}
}

func TestGetUser_Integration(t *testing.T) {
	// Test the actual getUser method directly
	svc := NewMockUserService()
	user, _ := svc.CreateUser(context.Background(), "Test User", "test@example.com")

	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()

	handler.getUser(w, req, user.ID)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var userResp UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if userResp.ID != user.ID || userResp.Name != "Test User" {
		t.Errorf("unexpected user data: %+v", userResp)
	}
}

// Benchmark tests
func BenchmarkCreateUser(b *testing.B) {
	svc := NewMockUserService()
	handler := NewUserHandler(svc)

	body := `{"name":"Benchmark User","email":"bench@example.com"}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		w := httptest.NewRecorder()
		handler.createUser(w, req)
	}
}

func BenchmarkGetUser(b *testing.B) {
	svc := NewMockUserService()
	user, _ := svc.CreateUser(context.Background(), "Benchmark User", "bench@example.com")
	handler := NewUserHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		handler.getUser(w, req, user.ID)
	}
}
