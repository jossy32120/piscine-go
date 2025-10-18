package piscine

func AtoiBase(s string, base string) int {
	// Check if base is valid
	if !isValidBase(base) {
		return 0
	}

	// Create a map for quick lookup of digit values
	baseMap := make(map[byte]int)
	for i := 0; i < len(base); i++ {
		baseMap[base[i]] = i
	}

	// Convert string to integer in the given base
	result := 0
	baseLen := len(base)
	for i := 0; i < len(s); i++ {
		digitValue, exists := baseMap[s[i]]
		if !exists {
			return 0 // Invalid character in string
		}
		result = result*baseLen + digitValue
	}

	return result
}

func isValidBase(base string) bool {
	// Base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check for duplicate characters and + or -
	seen := make(map[byte]bool)
	for i := 0; i < len(base); i++ {
		char := base[i]
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}
