package piscine

func Unmatch(a []int) int {
	// Create a map to store the frequency of each element
	freq := make(map[int]int)

	// Count the occurrences of each element
	for _, num := range a {
		freq[num]++
	}

	// Check if any element has an odd count
	for num, count := range freq {
		if count%2 != 0 {
			return num // Return the first unmatched (odd count) element
		}
	}

	// Return -1 if all elements have a pair
	return -1
}
