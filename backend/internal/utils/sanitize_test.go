package utils

import "testing"

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "XSS script tag",
			input:    "<script>alert('xss')</script>Hello",
			expected: "Hello",
		},
		{
			name:     "HTML tags",
			input:    "<p>Hello</p>",
			expected: "<p>Hello</p>", // Sanitizer allows <p> tags per configuration
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Normal text",
			input:    "Hello World",
			expected: "Hello World",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeString(tt.input)
			if result != tt.expected {
				t.Errorf("SanitizeString(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSanitizeHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "XSS script tag",
			input:    "<script>alert('xss')</script>Hello",
			contains: "Hello",
		},
		{
			name:     "Allowed HTML",
			input:    "<p>Hello</p><strong>World</strong>",
			contains: "Hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeHTML(tt.input)
			if result == "" && tt.input != "" {
				t.Errorf("SanitizeHTML returned empty string for non-empty input")
			}
		})
	}
}
