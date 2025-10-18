package piscine

import (
	"unicode"
)

func IsAlpha(s string) bool {

	for _, ch := range s {

		if !(unicode.IsLetter(ch) || unicode.IsDigit(ch)) {
			return false
		}
	}

	return true
}
