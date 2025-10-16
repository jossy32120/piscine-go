package piscine

import "fmt"

// Checks if placing queen at row 'row' in column 'col' is safe
func isSafe(positions []int, row, col int) bool {
	for c := 0; c < col; c++ {
		r := positions[c]
		if r == row || // same row
			r-col+c == row || // same major diagonal
			r+col-c == row { // same minor diagonal
			return false
		}
	}
	return true
}

// Recursive function to place queens column by column
func solve(positions []int, col int) {
	if col == 8 {
		// Print solution
		for _, r := range positions {
			fmt.Print(r + 1) // +1 because rows start at 1
		}
		fmt.Println()
		return
	}

	for row := 0; row < 8; row++ {
		if isSafe(positions, row, col) {
			positions[col] = row
			solve(positions, col+1)
		}
	}
}

// Public function to start solving
func EightQueens() {
	positions := make([]int, 8) // positions[col] = row of queen in col
	solve(positions, 0)
}
