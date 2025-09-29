package helper

import "strconv"

// ParsePositiveInt parses a string to a positive integer with default.
func ParsePositiveInt(value string, defaultVal int) int {
	if value == "" {
		return defaultVal
	}
	if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
		return parsed
	}
	return defaultVal
}

func ParseBoundedInt(value string, defaultVal, maxLimit int) int {
	if value == "" {
		return defaultVal
	}
	if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 && parsed <= maxLimit {
		return parsed
	}
	return defaultVal
}
