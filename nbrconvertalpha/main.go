package main

import "os"

func main() {

	var isUpper bool
	var args []string
	if len(os.Args) > 1 && os.Args[1] == "--upper" {
		isUpper = true
		args = os.Args[2:]
	} else {
		args = os.Args[1:]
	}

	var result []rune

	for _, arg := range args {

		n := 0
		for i := 0; i < len(arg); i++ {

			if arg[i] >= '0' && arg[i] <= '9' {
				n = n*10 + int(arg[i]-'0')
			} else {
				n = -1
				break
			}
		}

		if n >= 1 && n <= 26 {

			letter := rune('a' + n - 1)

			if isUpper {
				letter = rune(letter - 32)
			}

			result = append(result, letter)
		} else {

			result = append(result, ' ')
		}
	}

	_, _ = os.Stdout.WriteString(string(result) + "\n")
}
