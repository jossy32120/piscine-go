package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	if str == "" {
		return map[string]int{}
	}

	// Split the string by spaces to get individual items
	items := split(str)

	// Create a map to store item counts
	summary := make(map[string]int)

	// Count occurrences of each item
	for _, item := range items {
		summary[item]++
	}

	return summary
}

// Helper function to split string by spaces
func split(s string) []string {
	var result []string
	var current strings.Builder

	for _, char := range s {
		if char == ' ' {
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(char)
		}
	}

	// Don't forget the last item
	if current.Len() > 0 {
		result = append(result, current.String())
	}

	return result
}
