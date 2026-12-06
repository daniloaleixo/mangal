package source

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	chapterNumberLabelRegex = regexp.MustCompile(`(?i)\b(?:chapter|ch\.?|episode|ep\.?)\s*(\d+(?:\.\d+)?)`)
	chapterNumberBareRegex  = regexp.MustCompile(`^\d+(?:\.\d+)?$`)
)

// ParseChapterNumber extracts the chapter number from a chapter name.
// It returns nil when the name carries no chapter number.
// A volume number alone never counts.
func ParseChapterNumber(name string) *float64 {
	var raw string

	if m := chapterNumberLabelRegex.FindStringSubmatch(name); m != nil {
		raw = m[1]
	} else if trimmed := strings.TrimSpace(name); chapterNumberBareRegex.MatchString(trimmed) {
		raw = trimmed
	} else {
		return nil
	}

	n, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil
	}

	return &n
}
