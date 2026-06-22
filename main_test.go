package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHandleIndex(t *testing.T) {
	t.Run("GET / returns 200 OK", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/", nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleIndex)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("POST / returns 400 Bad Request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, "/", nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleIndex)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("GET /invalid-route returns 404 Not Found", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/invalid-route", nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleIndex)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func TestHandleAsciiArt(t *testing.T) {
	t.Run("Valid Form Submission POST /ascii-art returns 200 OK", func(t *testing.T) {
		form := url.Values{}
		form.Add("text", "Hello World")
		form.Add("banner", "standard")

		req, err := http.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleAsciiArt)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusOK)
		}

		// Ensure the response contains visual elements generated from templates
		if !strings.Contains(rr.Body.String(), "<pre>") {
			t.Errorf("Expected output block '<pre>' tags to accompany rendered results")
		}
	})

	t.Run("Invalid Banner Type POST /ascii-art returns 404 Not Found", func(t *testing.T) {
		form := url.Values{}
		form.Add("text", "Hello")
		form.Add("banner", "fake_banner_style")

		req, err := http.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleAsciiArt)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})

	t.Run("Missing Parameters POST /ascii-art returns 400 Bad Request", func(t *testing.T) {
		form := url.Values{} // Completely blank submission parameters
		req, err := http.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handleAsciiArt)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("Wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})
}
