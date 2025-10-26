package piscine

import "fmt"

func DescendComb() {
	var combinations []string

	// Loop to generate all combinations
	for i := 99; i >= 0; i-- {
		for j := 99; j >= 0; j-- {
			if i != j {
				// Format the numbers to be two digits and store the combination
				combinations = append(combinations, fmt.Sprintf("%02d %02d", i, j))
			}
		}
	}

	// Print all combinations joined by ", "
	fmt.Println(fmt.Sprintf("%s", stringJoin(combinations, ", ")))
}

// Helper function to join strings with a separator
func stringJoin(arr []string, separator string) string {
	result := ""
	for i, str := range arr {
		if i > 0 {
			result += separator
		}
		result += str
	}
	return result
}
