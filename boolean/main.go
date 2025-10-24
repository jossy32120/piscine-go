package main

import (
	"fmt"
	"os"
)

func printStr(s string) {
	for _, r := range s {
		fmt.Print(string(r))
	}
	fmt.Println()
}

func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	
	lengthOfArg := len(os.Args) - 1 

	
	EvenMsg := "I have an even number of arguments"
	OddMsg := "I have an odd number of arguments"

	
	if isEven(lengthOfArg) {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}
