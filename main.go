package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"

	"ascii-art-web/internal/ascii"
	"ascii-art-web/internal/banner"
)

// PageData is passed to templates/index.html to display inputs and results
type PageData struct {
	Result string
	Input  string
	Banner string
}

// ErrorData is passed to templates/error.html to show beautiful error pages
type ErrorData struct {
	StatusCode int
	Message    string
}

func main() {
	// 1. Configure the static file server route for your CSS
	fs := http.FileServer(http.Dir("templates/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// 2. Register application page route endpoints
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ascii-art", handleAsciiArt)

	fmt.Println("Server successfully started on http://localhost:8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server failed to launch: %v\n", err)
		os.Exit(1)
	}
}

// renderErrorPage visually renders a 400, 404, or 500 block inside the browser window
func renderErrorPage(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status) // Set the structural network status code header
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		// Fallback print block if the error template file itself is missing or broken
		http.Error(w, fmt.Sprintf("%d - Internal Server Error: %s", status, message), status)
		return
	}
	tmpl.Execute(w, ErrorData{StatusCode: status, Message: message})
}

// GET / : Serves the main web form interface panel
func handleIndex(w http.ResponseWriter, r *http.Request) {
	// Catch any unregistered route links immediately (404)
	if r.URL.Path != "/" {
		renderErrorPage(w, http.StatusNotFound, "404 Page Not Found: The link you requested does not exist.")
		return
	}

	// Reject bad requests that don't use GET on the home page (400)
	if r.Method != http.MethodGet {
		renderErrorPage(w, http.StatusBadRequest, "400 Bad Request: This page layout expects a secure GET interaction.")
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderErrorPage(w, http.StatusInternalServerError, "500 Internal Server Error: Core UI component files missing.")
		return
	}
	tmpl.Execute(w, nil)
}

// POST /ascii-art : Handles form calculations and displays results
func handleAsciiArt(w http.ResponseWriter, r *http.Request) {
	// Reject anything that isn't a POST transaction loop (400)
	if r.Method != http.MethodPost {
		renderErrorPage(w, http.StatusBadRequest, "400 Bad Request: Form requests must use POST actions.")
		return
	}

	input := r.FormValue("text")
	bannerType := r.FormValue("banner")

	// Ensure inputs are completely provided (400)
	if input == "" || bannerType == "" {
		renderErrorPage(w, http.StatusBadRequest, "400 Bad Request: Text input or Font style choice is missing.")
		return
	}

	// Make sure that the input contains only standard ASCII characters
	if !isPureASCII(input) {
		renderErrorPage(w, http.StatusBadRequest, "400 Bad Request: Input contains non-ASCII characters. Only standard English characters are allowed.")
		return
	}

	// Block unauthorized or altered banner types (404)
	if bannerType != "standard" && bannerType != "shadow" && bannerType != "thinkertoy" {
		renderErrorPage(w, http.StatusNotFound, "404 Not Found: The selected ASCII font style choice is invalid.")
		return
	}

	// 1. Load the banner lines from your assets folder structure
	bannerLines, err := banner.LoadBanner(bannerType)
	if err != nil {
		// Handle missing file conditions (404) or system file corruption loops (500)
		if os.IsNotExist(err) {
			renderErrorPage(w, http.StatusNotFound, "404 Not Found: The system could not locate the requested banner file.")
		} else {
			renderErrorPage(w, http.StatusInternalServerError, "500 Internal Server Error: Kitchen engine failed to read banner dataset.")
		}
		return
	}

	// 2. Parse text layout configurations using your core package engine
	webInput := ascii.ConvertWebNewlines(input)
	asciiResult := ascii.Render(webInput, bannerLines)

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderErrorPage(w, http.StatusInternalServerError, "500 Internal Server Error: Form rendering UI engine failure.")
		return
	}

	data := PageData{
		Result: asciiResult,
		Input:  input,
		Banner: bannerType,
	}
	tmpl.Execute(w, data)
}

// isPureASCII checks if a string contains only standard printable ASCII characters and newlines
func isPureASCII(s string) bool {
	for _, r := range s {
		// Allow standard printable ASCII (32-126), carriage returns (\r), and line feeds (\n)
		if (r < 32 || r > 126) && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}


