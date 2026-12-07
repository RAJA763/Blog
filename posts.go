package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Post struct {
	ID        int64  `json:"id"`
	AuthorID  int64  `json:"author_id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type PostInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func validatePost(input *PostInput) error {

	input.Title = strings.TrimSpace(input.Title)
	input.Body = strings.TrimSpace(input.Body)

	if input.Title == "" || len(input.Title) > 200 {
		return errors.New("title must be 1 to 200 bytes")
	}

	if input.Body == "" || len(input.Body) > 10000 {
		return errors.New("title must be 1 to 10000 bytes")
	}

	return nil
}

func readPostId(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id < 1 {
		authError(w, http.StatusBadRequest, "post ID must be a positive number")
		return 0, false
	}

	return id, true 
}