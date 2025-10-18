package piscine

import (
	"unicode"
)

func IsLower(s string) bool {
	for _, ch := range s {
		if !unicode.IsLower(ch) {
			return false
		}
	}
	return true
}
