package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"

	"ascii-art-web/internal/ascii"
	"ascii-art-web/internal/banner"
)

// Data structure passed to the HTML template
type PageData struct {
	Result string
	Input  string
	Banner string
}

type ErrorData struct {
	StatusCode int
	Message    string
}

func main() {
	fs := http.FileServer(http.Dir("templates/static"))
	// Register route endpoints
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ascii-art", handleAsciiArt)

	fmt.Println("Server successfully started on http://localhost:8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server failed to launch: %v\n", err)
		os.Exit(1)
	}
}

// GET / : Serves the main UI page
func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
	renderErrorPage(w, http.StatusNotFound, "404 Page Not Found: The route you requested does not exist.")
	return
    }
	if r.Method != http.MethodGet {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error: Template missing", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)

}

// POST /ascii-art : Processes form data and serves the results
func handleAsciiArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	

	input := r.FormValue("text")
	bannerType := r.FormValue("banner")

	// Ensure inputs are present
	if input == "" || bannerType == "" {
		http.Error(w, "400 Bad Request: Missing input data", http.StatusBadRequest)
		return
	}

	// Strictly validate matching banner options
	if bannerType != "standard" && bannerType != "shadow" && bannerType != "thinkertoy" {
	renderErrorPage(w, http.StatusNotFound, "404 Not Found: The requested template banner type is invalid.")
	return
    }

	// 1. REUSE YOUR LOADER PACKAGE
	bannerLines, err := banner.LoadBanner(bannerType)
	if err != nil {
		http.Error(w, "504 Internal Server Error: Banner file not found", http.StatusNotFound)
		return
	}

	// 2. REUSE YOUR ASCII PACKAGE
	// HTML textareas send actual system linebreaks (\r\n or \n) instead of literal "\\n".
	// We convert them here so your existing Render logic processes them cleanly!
	webInput := ascii.ConvertWebNewlines(input)
	asciiResult := ascii.Render(webInput, bannerLines)

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Result: asciiResult,
		Input:  input,
		Banner: bannerType,
	}
	tmpl.Execute(w, data)
}


func renderErrorPage(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status) // Crucial: This tells the network layer what code it is (400, 404, 500)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		// Fallback if the error template itself is missing
		http.Error(w, fmt.Sprintf("%d - Internal Server Error: %s", status, message), status)
		return
	}
	tmpl.Execute(w, ErrorData{StatusCode: status, Message: message})
}
