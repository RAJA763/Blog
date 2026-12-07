package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	// Report any error returned by the server.
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}

}

func run() error {

	if err := godotenv.Load(); err != nil {
		return err
	}

	url := os.Getenv("DATABASE_URL")

	if url == "" {
		return errors.New("DATABASE_URL is required")
	}

	db, err := openDB(url)

	if err != nil {
		return err
	}

	defer db.Close()

	// Create a new HTTP request multiplexer.
	mux := http.NewServeMux()

	// Register a handler for GET requests to /health.
	mux.HandleFunc("GET /health", healthHandler(db))

	// Register a handler for POST request to /api/preview
	mux.HandleFunc("POST /api/preview", previewHandler)

	mux.HandleFunc("POST /api/auth/register", trustedBrowserRequest(registerHandler(db)))

	mux.HandleFunc("POST /api/auth/login", trustedBrowserRequest(loginHandler(db)))

	mux.HandleFunc("POST /api/auth/me", requireAuth(db, meHandler))

	mux.HandleFunc("POST /api/auth/logout", trustedBrowserRequest(logoutHandler(db)))

	mux.HandleFunc("POST /api/posts", trustedBrowserRequest(requireAuth(db, createPostHandler(db))))
	
	mux.HandleFunc("GET /api/posts", listPostHandler(db))
	
	mux.HandleFunc("GET /api/me/posts", requireAuth(db, myPostsHandler(db)))

	mux.HandleFunc("GET /api/posts/{id}", requireAuth(db, getPostHandler(db)))

	mux.HandleFunc("PUT /api/posts/{id}", requireAuth(db, updatePostHandler(db)))

	mux.HandleFunc("PATCH /api/posts/{id}/publish", trustedBrowserRequest(requireAuth(db, publishedPostHandler(db))))

	mux.HandleFunc("DELETE /api/posts/{id}", trustedBrowserRequest(requireAuth(db, deletePostHandler(db))))

	server := &http.Server{
		Addr:              "localhost:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Log the address the server will listen on.
	log.Println("Starting API at http://localhost:8080")

	// Start the HTTP server; this blocks until it exits.
	return server.ListenAndServe()

}
