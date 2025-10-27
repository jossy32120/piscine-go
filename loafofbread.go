package piscine

func LoafOfBread(str string) string {
	// Extract all non-space characters first
	nonSpace := ""
	for _, char := range str {
		if char != ' ' {
			nonSpace += string(char)
		}
	}

	if len(nonSpace) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0

	for i < len(nonSpace) {
		// Take 5 characters
		if i+5 <= len(nonSpace) {
			result += nonSpace[i : i+5]
			i += 5
		} else {
			// If less than 5 characters remain, just add them
			result += nonSpace[i:]
			break
		}

		// Skip 1 character if available and add space if more characters remain
		if i < len(nonSpace) {
			i += 1 // skip one character
			if i < len(nonSpace) {
				result += " "
			}
		}
	}

	return result + "\n"
}
