package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	skipNext := false
	charsProcessed := 0

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue // skip spaces
		}

		charsProcessed++

		if skipNext {
			skipNext = false
			continue
		}

		result += string(str[i])
		count++

		if count == 5 {
			if i+1 < len(str) { // Only add space if there are more characters
				result += " "
			}
			count = 0
			skipNext = true
		}
	}

	// Check if we have any valid 5-character groups
	if charsProcessed < 5 {
		return "Invalid Output\n"
	}

	return result + "\n"
}
