package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"
)

type PublishedInput struct {
	Published *bool `json:"published"`
}

func publishedPostHandler(db *sql.DB) authenticatedHandler {
	return func(w http.ResponseWriter, r *http.Request, user User) {
		id, ok := readPostId(w, r)

		if !ok {
			return 
		}
		
		var input PublishedInput
		if !readAuthJson(w, r, &input){
			return 
		}
		
		if input.Published == nil {
			authError(w, http.StatusBadRequest, "published must be set to true or false")
			return 
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		var post Post
		err := db.QueryRowContext(ctx, `
			UPDATE posts
			SET published = $1, updated_at = NOW()
			WHERE id = $2 AND author_id = $3
			RETURNING id, author_id, title, body, published, created_at, updated_at
		`, input.Published, id, user.ID).Scan(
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
			authError(w, http.StatusInternalServerError, "could not change publiscation status")
		}
		
		authJson(w, http.StatusOK, post)

	}

	
}