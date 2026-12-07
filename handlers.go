package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// PreviewInput Param
type PreviewInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Handle a request to create a preview
func previewHandler(w http.ResponseWriter, r *http.Request) {
	var input PreviewInput

	// Decode the JSON request body
	err := json.NewDecoder(r.Body).Decode(&input)

	// Validation for title
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		http.Error(w, "Title must not be empty", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Set the resposne content type to JSON
	w.Header().Set("Content-Type", "application/json")

	// Encode the preview as the JSON response
	err = json.NewEncoder(w).Encode(input)

	if err != nil {
		log.Printf("Send preview message: %v", err)
	}
}
