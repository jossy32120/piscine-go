package piscine

func DescendAppendRange(max, min int) []int {
	// If max is inferior or equal to min, return empty slice
	if max <= min {
		return []int{}
	}

	// Create an empty slice
	var result []int

	// Append values from max down to min+1
	for i := max; i > min; i-- {
		result = append(result, i)
	}

	return result
}
