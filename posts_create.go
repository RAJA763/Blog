package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func createPostHandler(db *sql.DB) authenticatedHandler {
	 return func(w http.ResponseWriter, r *http.Request, user User) {
		var input PostInput

		if !readAuthJson(w, r, &input) {
			return 
		}

		err := validatePost(&input)

		if err != nil {
			authError(w, http.StatusBadRequest, err.Error())
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		var post Post

		err = db.QueryRowContext(ctx, `
			INSERT INTO posts (author_id, title, body)
			VALUES ($1, $2, $3)
			RETURNING id, author_id, title, body, published, created_at, updated_at
		`,
			user.ID,
			input.Title,
			input.Body,
		).Scan(
			&post.ID,
			&post.AuthorID,
			&post.Title,
			&post.Body,
			&post.Published,
			&post.CreatedAt,
			&post.UpdatedAt,
		)

		if err != nil {
			log.Printf("create post: %v", err)
			authError(w, http.StatusInternalServerError, "could not create post")
			return 
		}

		authJson(w, http.StatusCreated, post)
	}
}