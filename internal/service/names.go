package service

import "strings"

// shortName: «Смирнов А. В.»
func shortName(last, first string, middle *string) string {
	parts := []string{last}
	if f := firstRune(first); f != "" {
		parts = append(parts, f+".")
	}
	if middle != nil {
		if m := firstRune(*middle); m != "" {
			parts = append(parts, m+".")
		}
	}
	return strings.Join(parts, " ")
}

// fullName: «Смирнов Алексей Владимирович»
func fullName(last, first string, middle *string) string {
	parts := []string{last, first}
	if middle != nil && *middle != "" {
		parts = append(parts, *middle)
	}
	return strings.Join(parts, " ")
}
