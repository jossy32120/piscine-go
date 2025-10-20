package main

import (
	"fmt"
	"piscine"
)

func main() {
	result := piscine.SplitWhiteSpaces("Hello  world\t\nGo")
	fmt.Println(result)
}
