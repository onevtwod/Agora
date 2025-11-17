package utils

import (
	"github.com/microcosm-cc/bluemonday"
)

var sanitizer *bluemonday.Policy

func init() {
	// Create a strict policy for user-generated content
	sanitizer = bluemonday.StrictPolicy()
	
	// Allow basic formatting for product descriptions and reviews
	sanitizer = bluemonday.UGCPolicy()
	
	// Remove all HTML tags for strict sanitization
	// For reviews and comments, we want to be very strict
	sanitizer = bluemonday.NewPolicy()
	sanitizer.AllowElements("p", "br", "strong", "em", "u")
	sanitizer.AllowAttrs("href").OnElements("a")
}

// SanitizeString sanitizes a string to prevent XSS attacks
func SanitizeString(input string) string {
	if input == "" {
		return input
	}
	return sanitizer.Sanitize(input)
}

// SanitizeHTML sanitizes HTML content
func SanitizeHTML(input string) string {
	if input == "" {
		return input
	}
	return sanitizer.Sanitize(input)
}

