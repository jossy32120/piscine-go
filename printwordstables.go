package piscine

func PrintWordsTables(a []string) {
	for _, word := range a {
		for i := 0; i < len(word); i++ {
			PrintRune(rune(word[i]))
		}
		PrintRune('\n')
	}
}
