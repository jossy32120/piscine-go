package piscine

func ActiveBits(n int) int {
	count := 0

	// Handle negative numbers by converting to two's complement
	if n < 0 {
		n = -n
	}

	// Count the number of 1 bits
	for n > 0 {
		if n&1 == 1 {
			count++
		}
		n = n >> 1
	}

	return count
}
