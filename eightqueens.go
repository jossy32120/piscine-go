package piscine

func EightQueens() {
	var positions [8]int
	for i := 0; i < 8; i++ {
		positions[i] = -1
	}

	var col int = 0
	var row int = 0

	for {
		// Find next row to try
		found := false
		for row < 8 {
			conflict := false
			for c := 0; c < col; c++ {
				if positions[c] == row || positions[c]-c == row-col || positions[c]+c == row+col {
					conflict = true
					break
				}
			}
			if !conflict {
				found = true
				break
			}
			row++
		}

		if found {
			positions[col] = row
			col++
			row = 0
			if col == 8 {
				// Print solution inline here (no helper)
				for i := 0; i < 8; i++ {
					// Convert digit and print using piscine.PrintRune (must be available)
					PrintRune(rune(positions[i] + 1 + '0'))
				}
				PrintRune('\n')
				col--
				row = positions[col] + 1
				positions[col] = -1
			}
		} else {
			col--
			if col < 0 {
				break
			}
			row = positions[col] + 1
			positions[col] = -1
		}
	}
}
