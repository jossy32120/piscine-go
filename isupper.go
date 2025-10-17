package piscine

func IsUpper(s string) bool {
	if s == "" {
		return false // Optional: consider empty string not uppercase
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
