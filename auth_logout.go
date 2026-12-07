package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func logoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sesssionCookieName)

		if err == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
			defer cancel()

			_, err = db.ExecContext(ctx, `
				DELETE FROM sessions WHERE token_hash = $1
			`, hashSessionToken(cookie.Value))

			if err != nil {
				log.Printf("delete session: %v", err)
				authError(w, http.StatusInternalServerError, "could not logout")
				return 
			}
		}

		clearSessionCookie(w)

		authJson(w, http.StatusOK, map[string]string{
			"message": "logged out",
		})
	}
}