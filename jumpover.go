package piscine

func JumpOver(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	result := ""

	// Start from index 2 (3rd character) and take every 3rd character
	for i := 2; i < len(str); i += 3 {
		result += string(str[i])
	}

	// If no third character was found, return newline
	if result == "" {
		return "\n"
	}

	return result + "\n"
}
