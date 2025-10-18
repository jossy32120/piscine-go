package main

import "os"

func main() {
	if len(os.Args) == 0 {
		return
	}
	prog := os.Args[0]

	last := -1
	for i := 0; i < len(prog); i++ {
		c := prog[i]
		if c == '/' || c == '\\' {
			last = i
		}
	}
	if last != -1 {
		prog = prog[last+1:]
	}

	_, _ = os.Stdout.WriteString(prog + "\n")
}
