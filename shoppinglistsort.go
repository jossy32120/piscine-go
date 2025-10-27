package piscine

func ShoppingListSort(slice []string) []string {
	// Create a new slice without using make or copy
	result := []string{}

	// Copy elements manually by appending
	for i := 0; i < len(slice); i++ {
		result = append(result, slice[i])
	}

	// Bubble sort by string length
	n := len(result)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if len(result[j]) > len(result[j+1]) {
				// Swap the elements
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}

	return result
}
