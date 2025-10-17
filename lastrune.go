package piscine

func LastRune(s string) rune {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0 // return zero value if string is empty
	}
	return runes[len(runes)-1]
}
