package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"
)

type UserHandler struct {
	svc UserServiceInterface
}

func NewUserHandler(svc UserServiceInterface) *UserHandler {
	return &UserHandler{svc: svc}
}

// Users handles POST /users
func (h *UserHandler) Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createUser(w, r)
	default:
		http.Error(w, "method not alowed", http.StatusMethodNotAllowed)
	}
}

func (h *UserHandler) createUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	user, err := h.svc.CreateUser(r.Context(), req.Name, req.Email)
	fmt.Printf("user: %v\n", user)
	if err != nil {
		switch err {
		case ErrInvalidInput:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case ErrEmailExists:
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *UserHandler) UserByID(w http.ResponseWriter, r *http.Request) {
	// expect path /users/{id}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	idStr = path.Clean("/" + idStr)
	idStr = strings.TrimPrefix(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	h.getUser(w, r.WithContext(context.Background()), id)
}

func (h *UserHandler) getUser(w http.ResponseWriter, r *http.Request, id int64) {
	user, err := h.svc.GetUserByID(r.Context(), id)
	if err != nil {
		if err == ErrNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	resp := UserResponse{ID: user.ID, Name: user.Name, Email: user.Email}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
