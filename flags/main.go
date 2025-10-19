package main

import (
	"flag"
	"fmt"
	"sort"
)

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

func main() {
	// Define flags
	insertFlag := flag.String("insert", "", "String to insert into the argument string.")
	orderFlag := flag.Bool("order", false, "Flag to order the string.")
	insertShort := flag.String("i", "", "Short version of --insert.")
	orderShort := flag.Bool("o", false, "Short version of --order.")

	// Parse flags
	flag.Parse()

	// Handle help command
	if len(flag.Args()) == 0 || *insertFlag == "" && *orderFlag == false && *insertShort == "" && !*orderShort {
		printHelp()
		return
	}

	// Get argument string
	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Error: No string argument provided.")
		return
	}
	str := args[0]

	// Handle --insert or -i
	if *insertFlag != "" || *insertShort != "" {
		insert := *insertFlag
		if *insertShort != "" {
			insert = *insertShort
		}
		str = insert + str
	}

	// Handle --order or -o
	if *orderFlag || *orderShort {
		// Convert string to slice of runes for sorting
		s := []rune(str)
		sort.Slice(s, func(i, j int) bool {
			return s[i] < s[j]
		})
		str = string(s)
	}

	// Output the final string
	fmt.Println(str)
}
