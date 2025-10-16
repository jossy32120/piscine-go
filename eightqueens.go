package piscine

func EightQueens() {
	var positions [8]int
	var col int = 0

	var isSafe func(col int, row int) bool
	isSafe = func(col int, row int) bool {
		for c := 0; c < col; c++ {
			if positions[c] == row ||
				positions[c]-c == row-col ||
				positions[c]+c == row+col {
				return false
			}
		}
		return true
	}

	var printSolution func()
	printSolution = func() {
		for i := 0; i < 8; i++ {
			PrintRune(rune(positions[i] + 1 + '0'))
		}
		PrintRune('\n')
	}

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
