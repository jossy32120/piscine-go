package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	skipNext := false

	for _, char := range str {
		if char == ' ' {
			continue // skip spaces
		}

		if skipNext {
			skipNext = false
			continue
		}

		result += string(char)
		count++

		if count == 5 {
			result += " "
			count = 0
			skipNext = true
		}
	}

	// Remove trailing space if exists
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	if len(result) == 0 || count > 0 && count < 5 {
		return "Invalid Output\n"
	}

	return result + "\n"
}
