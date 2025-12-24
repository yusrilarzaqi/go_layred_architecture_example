package main

import (
	"log"
	"net/http"
)

func main() {
	repo := NewInMemoryUserRepository()
	svc := NewUserService(repo)
	h := NewUserHandler(svc)

	http.HandleFunc("/users", h.Users)
	http.HandleFunc("/users/", h.UserByID)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
