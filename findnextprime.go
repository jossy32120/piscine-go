package piscine

func FindNextPrime(nb int) int {
	// Handle numbers less than 2
	if nb <= 2 {
		return 2
	}

	// If the number is even and greater than 2, make it odd
	if nb%2 == 0 {
		nb++
	}

	// Check numbers starting from nb
	for {
		if IsPrime(nb) {
			return nb
		}
		// Skip even numbers by adding 2
		nb += 2
	}
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}

	// Check divisors up to sqrt(n)
	// Use 6k ± 1 optimization for faster checking
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}
