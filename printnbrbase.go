package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Check if base is valid
	if !isValidBasePrint(nbr, base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	// Handle negative numbers
	if nbr < 0 {
		z01.PrintRune('-')
		// Handle minimum int value edge case
		if nbr == -9223372036854775808 {
			// Special handling for min int to avoid overflow
			PrintNbrBase(-(nbr / len(base)), base)
			z01.PrintRune(rune(base[-(nbr % len(base))]))
			return
		}
		nbr = -nbr
	}

	// Convert and print the number
	if nbr >= len(base) {
		PrintNbrBase(nbr/len(base), base)
	}
	z01.PrintRune(rune(base[nbr%len(base)]))
}

func isValidBasePrint(nbr int, base string) bool {
	// Base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check for duplicate characters and + or -
	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}
