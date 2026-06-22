package ascii

import (
	"testing"
)

func TestIsOnlyNewLines(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"\\n", true},
		{"\\n\\n\\n", true},
		{"Hello\\n", false},
		{"\\nWorld", false},
		{"", true},
	}

	for _, test := range tests {
		result := IsOnlyNewLines(test.input)
		if result != test.expected {
			t.Errorf("IsOnlyNewLines(%q) = %v; want %v", test.input, result, test.expected)
		}
	}
}

func TestConvertWebNewlines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Windows style line break",
			input:    "Hello\r\nThere",
			expected: "Hello\\nThere",
		},
		{
			name:     "Linux style line break",
			input:    "Hello\nThere",
			expected: "Hello\\nThere",
		},
		{
			name:     "No line break changes nothing",
			input:    "Hello World",
			expected: "Hello World",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertWebNewlines(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertWebNewlines() = %q; want %q", result, tt.expected)
			}
		})
	}
}

func TestRenderBasicBounds(t *testing.T) {
	// Dummy banner slice imitating an empty dataset mapping to verify index logic doesn't crash on blank values
	dummyBanner := make([]string, 1000)
	t.Run("Empty Input returns empty string", func(t *testing.T) {
		if result := Render("", dummyBanner); result != "" {
			t.Errorf("Expected empty string response, got %q", result)
		}
	})

	t.Run("Pure structural breaks loop clean", func(t *testing.T) {
		result := Render("\\n\\n", dummyBanner)
		expected := "\n\n"
		if result != expected {
			t.Errorf("Newline parser loop deviation. Got %q, want %q", result, expected)
		}
	})
}


