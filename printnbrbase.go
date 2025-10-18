package piscine

// isValidBase checks if the base is valid (only unique characters, not empty)
func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, c := range base {
		if seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
