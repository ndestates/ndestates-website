package seo

import (
	"fmt"
	"strings"
)

const (
	// SiteName is the brand name used in titles
	SiteName = "ND Estates"

	// SiteTagline is the main tagline for the homepage
	SiteTagline = "Jersey Property Sales, Lettings & Management"

	// BaseURL is the production domain (update when deploying)
	BaseURL = "https://ndestates.com"

	// DefaultOGImage is the fallback Open Graph image path
	DefaultOGImage = "/lib/img/og-default.jpg"
)

// BuildTitle creates a consistent page title with site branding.
// Returns "pageTitle | ND Estates" or "ND Estates | Jersey Property Sales..." for empty input.
func BuildTitle(pageTitle string) string {
	if pageTitle == "" {
		return fmt.Sprintf("%s | %s", SiteName, SiteTagline)
	}
	return fmt.Sprintf("%s | %s", pageTitle, SiteName)
}

// BuildCanonicalURL creates the full canonical URL for a page path.
// Example: BuildCanonicalURL("/properties/for-sale") returns "https://ndestates.com/properties/for-sale"
func BuildCanonicalURL(path string) string {
	return BaseURL + path
}

// BuildOGImageURL creates the full URL for an Open Graph image.
// If imagePath is empty, returns the default OG image URL.
func BuildOGImageURL(imagePath string) string {
	if imagePath == "" {
		return BaseURL + DefaultOGImage
	}

	if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
		return imagePath
	}
	return BaseURL + imagePath
}

// TruncateDescription ensures description is within optimal SEO length (150-160 chars).
// Truncates at word boundary and adds ellipsis if needed.
func TruncateDescription(text string, maxLen int) string {
	if maxLen == 0 {
		maxLen = 155
	}
	text = strings.TrimSpace(text)
	if len(text) <= maxLen {
		return text
	}

	truncated := text[:maxLen]
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > 0 {
		truncated = truncated[:lastSpace]
	}
	return truncated + "..."
}

// StripHTML removes HTML tags from text (simple implementation for descriptions).
func StripHTML(text string) string {
	var result strings.Builder
	inTag := false
	for _, r := range text {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			result.WriteRune(r)
		}
	}
	return strings.TrimSpace(result.String())
}

// ExtractFirstSentence returns the first sentence from text (up to first period).
func ExtractFirstSentence(text string) string {
	text = StripHTML(text)
	if idx := strings.Index(text, ". "); idx > 0 {
		return text[:idx+1]
	}
	if idx := strings.Index(text, ".\n"); idx > 0 {
		return text[:idx+1]
	}
	if strings.HasSuffix(text, ".") {
		return text
	}
	return text
}
