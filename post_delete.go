package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func deletePostHandler(db *sql.DB) authenticatedHandler {
	return func(w http.ResponseWriter, r *http.Request, user User) {
		id, ok := readPostId(w, r)

		if !ok {
			return 
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		result, err := db.ExecContext(ctx, `
			DELETE FROM posts
			WHERE id = $1 AND author_id = $2
		`,id, user.ID)

		if err != nil {
			log.Printf("count deleted posts: %v", err)
			authError(w, http.StatusInternalServerError, "could not delete post")
			return 
		}

		count, err := result.RowsAffected()
		if err != nil {
			log.Printf("count deleted posts: %v", err)
			authError(w, http.StatusInternalServerError, "could not confirm deletion")
			return 
		}

		if count == 0 {
			authError(w, http.StatusNotFound, "post not found")
			return 
		}
		
		w.WriteHeader(http.StatusNoContent)
	}
}