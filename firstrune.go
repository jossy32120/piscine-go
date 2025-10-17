package piscine

func FirstRune(s string) rune {
	for _, r := range s {
		return r // return the first rune found
	}
	return 0 // return 0 if the string is empty
}
