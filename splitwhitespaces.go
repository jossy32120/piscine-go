package piscine

func SplitWhitespaces(s string) []string {
	var result []string
	var currentWord string

	for _, char := range s {
		if char == ' ' || char == '\t' || char == '\n' {
			if currentWord != "" {
				result = append(result, currentWord)
				currentWord = ""
			}
		} else {
			currentWord += string(char)
		}
	}

	if currentWord != "" {
		result = append(result, currentWord)
	}

	return result
}
