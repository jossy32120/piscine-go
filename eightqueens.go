package piscine

func EightQueens() {
	var positions [8]int

	// Checks if placing a queen at (row, col) is safe
	var isSafe func(col, row int) bool
	isSafe = func(col, row int) bool {
		for c := 0; c < col; c++ {
			r := positions[c]
			if r == row || r-c == row-col || r+c == row+col {
				return false
			}
		}
		return true
	}

	// Prints a solution line (row positions +1, as digits)
	var printSolution func()
	printSolution = func() {
		for i := 0; i < 8; i++ {
			PrintRune(rune(positions[i] + 1 + '0'))
		}
		PrintRune('\n')
	}

	// Recursive solver placing queen column by column
	var solve func(col int)
	solve = func(col int) {
		if col == 8 {
			printSolution()
			return
		}
		for row := 0; row < 8; row++ {
			if isSafe(col, row) {
				positions[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}
