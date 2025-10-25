package piscine

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for _, s := range tab {
		if f(s) {
			count++
		}
	}
	return count
}

// Make sure this line ends with a newline (press Enter after the closing brace)
