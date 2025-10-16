package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	// Create a slice to represent the board
	// Each index represents a column, value represents the row
	board := make([]int, 8)

	// Start the recursive solving from the first column
	solveQueens(board, 0)
}

func solveQueens(board []int, col int) {
	// If all 8 queens are placed, print the solution
	if col == 8 {
		printBoard(board)
		return
	}

	// Try placing queen in each row of current column
	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solveQueens(board, col+1)
		}
	}
}

func isSafe(board []int, col int, row int) bool {
	// Check if placing a queen at (col, row) is safe
	for i := 0; i < col; i++ {
		// Check same row
		if board[i] == row {
			return false
		}
		// Check diagonals
		if abs(board[i]-row) == abs(i-col) {
			return false
		}
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func printBoard(board []int) {
	// Print the solution using only z01.PrintRune
	for i := 0; i < 8; i++ {
		// Convert the number to a rune and print it
		z01.PrintRune(rune(board[i] + '0'))
	}
	z01.PrintRune('\n')
}
