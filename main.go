package main

import (
	"go-ddd/handlers"
	"go-ddd/repositories"
	"go-ddd/services"
	"log"
	"net/http"

	"github.com/jackc/pgx"
)

func main() {
	conn, err := pgx.Connect(pgx.ConnConfig{
		Port:     5000,
		Database: "databse",
	})

	if err != nil {
		log.Println("error connecting to database:", err)
		panic(1)
	}

	defer conn.Close()

	// userRepo;
	userRepo := repositories.NewUserRepo(conn)

	// user service;
	userService := services.NewUserService(userRepo)

	// userHandlers;
	userHandlers := handlers.NewUserHandler(userService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /register", userHandlers.RegisterUserHandler)

	http.ListenAndServe(":3000", mux)
}
