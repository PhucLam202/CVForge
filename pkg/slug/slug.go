package slug

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// nonAlphaNum matches any run of characters that should become a dash.
	nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)
	// trimDash removes leading/trailing dashes after normalization.
	trimDash = regexp.MustCompile(`^-+|-+$`)
)

// FromTitle converts a CV title into a URL-friendly slug.
func FromTitle(title string) string {
	value := strings.ToLower(strings.TrimSpace(title))
	value = nonAlphaNum.ReplaceAllString(value, "-")
	value = trimDash.ReplaceAllString(value, "")
	if value == "" {
		return "cv"
	}
	return value
}

// WithSuffix appends a numeric suffix when the base slug already exists.
func WithSuffix(base string, suffix int) string {
	if suffix <= 0 {
		return base
	}
	return base + "-" + strconv.Itoa(suffix)
}
