package piscine

func StringToIntSlice(str string) []int {
	// Create a slice with the same length as the string
	result := make([]int, len(str))

	// Convert each character to its ASCII value
	for i, char := range str {
		result[i] = int(char)
	}

	return result
}
