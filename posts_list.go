package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func listPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		rows, err := db.QueryContext(ctx, `
			SELECT id, author_id, title, body, published, created_at, updated_at
			FROM posts
			WHERE published = TRUE
			ORDER BY created_at DESC, id DESC
			LIMIT 50
		`,)

		if err != nil {
			log.Printf("list posts: %v", err)
			authError(w, http.StatusInternalServerError, "could not load posts")
			return 
		}

		defer rows.Close()

		posts := []Post{}

		for rows.Next() {
			var post Post

			err = rows.Scan(
				&post.ID,
				&post.AuthorID,
				&post.Title,
				&post.Body,
				&post.Published,
				&post.CreatedAt,
				&post.UpdatedAt,
			)

			if err != nil {
				log.Printf("scan posts: %v", err)
				authError(w, http.StatusInternalServerError, "could not load posts")
				return 
			}

			posts = append(posts, post)
		}

		if err = rows.Err(); err != nil {
			log.Printf("read posts: %v", err)
			authError(w, http.StatusInternalServerError, "could not load posts")
			return 
		}

		authJson(w, http.StatusOK, posts)
	}
}