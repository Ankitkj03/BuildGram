package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"buildgram/db"
	"buildgram/handlers"
	"buildgram/middleware"
)

func main() {
	godotenv.Load()

	if err := db.Connect(); err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer db.Pool.Close()

	if err := db.RunMigrations("./migrations"); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.CORS)

	// Serve uploaded files
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	r.Handle("/uploads/*", http.StripPrefix("/uploads/",
		http.FileServer(http.Dir(uploadDir))))

	// Serve React SPA for production Railway deployments
	if _, err := os.Stat("./client/dist"); err == nil {
		fs := http.FileServer(http.Dir("./client/dist"))
		r.Get("/assets/*", fs.ServeHTTP)
		r.Get("/favicon.ico", fs.ServeHTTP)
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, "./client/dist/index.html")
		})
	}

	// Auth routes (public)
	r.Post("/auth/register", handlers.Register)
	r.Post("/auth/login", handlers.Login)

	// Protected API routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth)

		// Posts
		r.Post("/api/posts", handlers.CreatePost)
		r.Get("/api/posts/{id}", handlers.GetPost)
		r.Delete("/api/posts/{id}", handlers.DeletePost)
		r.Post("/api/posts/{id}/like", handlers.LikePost)
		r.Delete("/api/posts/{id}/like", handlers.UnlikePost)
		r.Post("/api/posts/{id}/comment", handlers.CreateComment)

		// Feed
		r.Get("/api/feed", handlers.GetFeed)

		// Users
		r.Get("/api/users/{id}", handlers.GetUser)
		r.Patch("/api/users/me", handlers.UpdateMe)
		r.Post("/api/users/{id}/follow", handlers.FollowUser)
		r.Delete("/api/users/{id}/follow", handlers.UnfollowUser)

		// Notifications
		r.Get("/api/notifications", handlers.GetNotifications)
		r.Post("/api/notifications/read", handlers.MarkNotificationsRead)

		// Search
		r.Get("/api/search", handlers.Search)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("server listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
