package piscine

func RecursiveFactorial(nb int) int {
	// Handle negative numbers and overflow cases
	if nb < 0 || nb > 20 {
		return 0
	}

	// Base case: 0! = 1
	if nb == 0 {
		return 1
	}

	// Recursive case: n! = n * (n-1)!
	return nb * RecursiveFactorial(nb-1)
}
