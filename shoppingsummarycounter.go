package piscine

import (
	"fmt"
	"strings"
)

func ShoppingSummaryCounter(input string) map[string]int {
	// Split the input string by spaces
	items := strings.Fields(input)

	// Create a map to count occurrences
	counts := make(map[string]int)

	// Loop through each item and increment its count
	for _, item := range items {
		counts[item]++
	}

	return counts
}

func main() {
	input := "Burger Burger Water Coffe    e Water Chips Carrot"
	result := ShoppingSummaryCounter(input)

	// Print the result
	fmt.Println(result)
}
