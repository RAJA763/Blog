package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"
)

func getPostHandler(db *sql.DB) authenticatedHandler {
	return func(w http.ResponseWriter, r *http.Request, user User) {
		id, ok := readPostId(w, r)

		if !ok {
			return 
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		var post Post

		err := db.QueryRowContext(ctx, `
			SELECT id, author_id, title, body, published, created_at, updated_at
			FROM posts
			WHERE id = $1 AND author_id = $2
		`, id, user.ID).Scan(
			&post.ID,
			&post.AuthorID,
			&post.Title,
			&post.Body,
			&post.Published,
			&post.CreatedAt,
			&post.UpdatedAt,
		)

		if errors.Is(err, sql.ErrNoRows) {
			authError(w, http.StatusNotFound, "post not found")
			return 
		}

		if err != nil {
			log.Printf("get post: %v", err)
			authError(w, http.StatusInternalServerError, "could not load post")
			return 
		}

		authJson(w, http.StatusOK, post)
	}
}