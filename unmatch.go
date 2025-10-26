package piscine

func Unmatch(a []int) int {
	// Create a map to count occurrences of each number
	count := make(map[int]int)

	// Count occurrences of each number
	for _, num := range a {
		count[num]++
	}

	// Find the number that appears an odd number of times
	for num, freq := range count {
		if freq%2 != 0 {
			return num
		}
	}

	// If all numbers have pairs, return -1
	return -1
}
