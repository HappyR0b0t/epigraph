package classifier

import (
	"strings"
	"unicode/utf8"
)

type QuoteType string

const (
	TypeDialogue    QuoteType = "dialogue"
	TypeReflection  QuoteType = "reflection"
	TypeDescription QuoteType = "description"
	TypeAny         QuoteType = "any"
)

// Classify determines the type of the paragraph based on heuristics
func Classify(text string) QuoteType {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}

	// Dialogue: contains quotation marks or starts with em-dash
	if strings.ContainsAny(text, "\"\u201C\u201D\u00AB\u00BB") || strings.HasPrefix(text, "—") || strings.HasPrefix(text, "--") {
		return TypeDialogue
	}

	// Reflection: first-person mental verbs
	// Basic check: lowercase to detect standard usage
	lower := strings.ToLower(text)
	reflectionMarkers := []string{
		"i thought", "i felt", "i wondered", "i realized", "my mind",
		"i considered", "it seemed to me",
	}
	for _, marker := range reflectionMarkers {
		if strings.Contains(lower, marker) {
			return TypeReflection
		}
	}

	// Description: Not Dialogue, Not Reflection, > 150 chars
	if utf8.RuneCountInString(text) > 150 {
		return TypeDescription
	}

	return "" // Unclassified or too short
}
