package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/christer/go-mongo-app/config"
	"github.com/christer/go-mongo-app/handlers"
	"github.com/christer/go-mongo-app/middleware"
	"github.com/go-chi/chi/v5"
	chimiddle "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.LoadConfig()

	err := config.ConnectMongo(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer config.DisconnectMongo()

	db := config.GetDB(cfg)

	router := chi.NewRouter()
	router.Use(chimiddle.Logger)
	router.Use(chimiddle.Recoverer)

	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)

	authHandler := handlers.NewAuthHandler(db, cfg.JWTSecret)
	postHandler := handlers.NewPostHandler(db)
	userHandler := handlers.NewUserHandler(db)

	router.Post("/api/auth/register", authHandler.Register)
	router.Post("/api/auth/login", authHandler.Login)

	router.Get("/api/posts", postHandler.GetAllPosts)
	router.Get("/api/posts/{id}", postHandler.GetPost)
	router.With(authMiddleware.ProtectedRoute).Post("/api/posts", postHandler.CreatePost)
	router.With(authMiddleware.ProtectedRoute).Put("/api/posts/{id}", postHandler.UpdatePost)
	router.With(authMiddleware.ProtectedRoute).Delete("/api/posts/{id}", postHandler.DeletePost)
	router.Get("/api/users/{id}", userHandler.GetUser)

	log.Printf("Starting server on port %s...\n", cfg.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", cfg.Port), router))
}
