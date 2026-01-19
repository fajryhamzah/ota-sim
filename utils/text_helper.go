package utils

import "strings"

func NormalizeText(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
