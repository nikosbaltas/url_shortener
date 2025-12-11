package utils

import (
	"fmt"
	"regexp"
)

var (
	// Base62 pattern (alphanumeric only)
	shortCodePattern = regexp.MustCompile(`^[0-9a-zA-Z]+$`)

	// Reserved words that conflict with API routes
	reservedShortCodes = map[string]bool{
		"urls":   true,
		"health": true,
		"api":    true,
		"admin":  true,
	}
)

func ValidateShortCode(code string) error {
	if code == "" {
		return fmt.Errorf("short code cannot be empty")
	}

	if len(code) > 10 {
		return fmt.Errorf("short code cannot exceed 10 characters")
	}

	if !shortCodePattern.MatchString(code) {
		return fmt.Errorf("short code must contain only alphanumeric characters (0-9, a-z, A-Z)")
	}

	if reservedShortCodes[code] {
		return fmt.Errorf("short code '%s' is reserved and cannot be used", code)
	}

	return nil
}
