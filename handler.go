package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.Error(w, "404 Page Not Found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Template error:", err)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Template Execution error:", err)
		return
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	// Get form values
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate input
	if text == "" {
		http.Error(w, "400 Bad Request: Text cannot be empty", http.StatusBadRequest)
		return
	}

	// Validate banner
	validBanners := map[string]bool{
		"standard":   true,
		"shadow":     true,
		"thinkertoy": true,
	}
	if !validBanners[banner] {
		http.Error(w, "Bad Request: Invalid banner selection", http.StatusBadRequest)
		return
	}

	// Generate ASCII art
	result, err := generateASCIIArt(text, banner)

	if err != nil {
		if err.Error() == "invalid banner file format" {
			http.Error(w, "400 banner file not available", http.StatusBadRequest)
			return
		}
		if err.Error() == "Invalid Character" {
			http.Error(w, "400 Invalid character", http.StatusBadRequest)
			return
		}
	}

	// Prepare data for template
	data := PageData{
		Result: result,
		Input:  text,
		Banner: banner,
	}

	// Parse and execute template with result
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Template error:", err)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Template execution error:", err)
	}
}
