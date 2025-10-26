package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	if str == "" {
		return map[string]int{}
	}

	// Split the string manually
	items := []string{}
	current := ""

	for _, char := range str {
		if char == ' ' {
			if current != "" {
				items = append(items, current)
				current = ""
			}
			// Skip multiple spaces - don't add empty strings
		} else {
			current += string(char)
		}
	}

	// Don't forget the last item
	if current != "" {
		items = append(items, current)
	}

	// Count occurrences
	summary := make(map[string]int)
	for _, item := range items {
		summary[item]++
	}

	return summary
}
