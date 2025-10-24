package main

import (
	"os"
)

func printStr(s string) {
	for _, r := range s {
		os.Stdout.Write([]byte{byte(r)})
	}
	os.Stdout.Write([]byte("\n"))
}

func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	lengthOfArg := len(os.Args) - 1 

	EvenMsg :=
	OddMsg := 

	if isEven(lengthOfArg) {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}
