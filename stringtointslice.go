package piscine

func StringToIntSlice(str string) []int {
	var result []int

	// Iterate through each rune in the string
	for _, char := range str {
		result = append(result, int(char))
	}

	return result
}
