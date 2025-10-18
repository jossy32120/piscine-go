package piscine

func Capitalize(s string) string {
	result := []rune(s)
	capitalizeNext := true

	for i, char := range result {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			// Alphanumeric character
			if capitalizeNext {
				// Capitalize if it's a letter
				if char >= 'a' && char <= 'z' {
					result[i] = char - 32
				}
				capitalizeNext = false
			} else {
				// Lowercase if it's a letter
				if char >= 'A' && char <= 'Z' {
					result[i] = char + 32
				}
			}
		} else {
			// Non-alphanumeric character - marks start of new word
			capitalizeNext = true
		}
	}
	return string(result)
}
