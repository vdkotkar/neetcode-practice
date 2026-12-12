package main

/* Determine if a 9 x 9 Sudoku board is valid. Only the filled cells need to be validated according to the following rules:

Each row must contain the digits 1-9 without repetition.
Each column must contain the digits 1-9 without repetition.
Each of the nine 3 x 3 sub-boxes of the grid must contain the digits 1-9 without repetition.
Note:

A Sudoku board (partially filled) could be valid but is not necessarily solvable.
Only the filled cells need to be validated according to the mentioned rules.
*/

func isValidSudoku(board [][]byte) bool {
	// Create 9 maps each for rows, 9 for columns, and 9 for 3x3 boxes
	rows := make([]map[byte]bool, 9)
	cols := make([]map[byte]bool, 9)
	boxes := make([]map[byte]bool, 9)

	for i := 0; i < 9; i++ {
		rows[i] = make(map[byte]bool)
		cols[i] = make(map[byte]bool)
		boxes[i] = make(map[byte]bool)
	}

	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			val := board[r][c]
			if val == '.' {
				continue
			}

			// 3*3 grids from sudoku are converted to 9 boxes with this formula
			boxIdx := (r/3)*3 + (c / 3)

			// Check if we have already seen this character
			if rows[r][val] || cols[c][val] || boxes[boxIdx][val] {
				return false
			}

			// Mark character as seen
			rows[r][val] = true
			cols[c][val] = true
			boxes[boxIdx][val] = true
		}
	}

	return true
}

