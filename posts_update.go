package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"
)

func updatePostHandler(db *sql.DB) authenticatedHandler {
	return func(w http.ResponseWriter, r *http.Request, user User) {
		id, ok := readPostId(w, r)

		if !ok {
			return 
		}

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
			UPDATE posts
			SET title = $1, body = $2, updated_at = NOW()
			WHERE id = $3 AND author_id = $4
			RETURNING id, author_id, title, body, published, created_at, updated_at
		`, input.Title, input.Body, id, user.ID).Scan(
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
			log.Printf("update post: %v", err)
			authError(w, http.StatusInternalServerError, "could not update post")
		}
		
		authJson(w, http.StatusOK, post)
	}
}