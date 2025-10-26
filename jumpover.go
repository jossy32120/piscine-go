package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	if str == "" {
		z01.PrintRune('\n')
		return "\n"
	}

	// Build the result string
	var result []rune
	for i := 2; i < len(str); i += 3 {
		result = append(result, rune(str[i]))
	}

	// If no third character
	if len(result) == 0 {
		z01.PrintRune('\n')
		return "\n"
	}

	// Print the result
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')

	// Return the string representation
	return string(result) + "\n"
}
