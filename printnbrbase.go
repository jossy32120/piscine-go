func PrintNbrBase(nbr int, base string) {

	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')

		if nbr == -9223372036854775808 {

			PrintNbrBase(-(nbr / len(base)), base)
			z01.PrintRune(rune(base[-(nbr % len(base))]))
			return
		}
		nbr = -nbr
	}

	if nbr >= len(base) {
		PrintNbrBase(nbr/len(base), base)
	}
	z01.PrintRune(rune(base[nbr%len(base)]))
}

func isValidBase(base string) bool {

	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, char := range base {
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