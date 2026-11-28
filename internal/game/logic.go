package game

import "math/rand"

// position represents a row/column coordinate.
type position struct {
	row, col int
}

// countAdjacentTurds counts how many turds are adjacent to the cell at (row, col).
//
// We check all 8 neighbors by iterating dr (delta row) and dc (delta column)
// from -1 to +1, which gives us a 3x3 grid centered on the current cell:
//
//	  dc:  -1     0    +1
//	      ┌─────┬─────┬─────┐
//	dr=-1 │ NW  │  N  │ NE  │
//	      ├─────┼─────┼─────┤
//	dr=0  │  W  │CELL │  E  │
//	      ├─────┼─────┼─────┤
//	dr=+1 │ SW  │  S  │ SE  │
//	      └─────┴─────┴─────┘
func countAdjacentTurds(hasTurd [][]bool, row, col int) int {
	height := len(hasTurd)
	if height == 0 {
		return 0
	}
	width := len(hasTurd[0])

	count := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			r, c := row+dr, col+dc
			if r >= 0 && r < height && c >= 0 && c < width && hasTurd[r][c] {
				count++
			}
		}
	}
	return count
}

// checkWin reports whether every non-turd cell has been revealed.
func checkWin(hasTurd [][]bool, isRevealed func(row, col int) bool) bool {
	height := len(hasTurd)
	if height == 0 {
		return false
	}
	width := len(hasTurd[0])
	if width == 0 {
		return false
	}

	turds, revealedSafe := 0, 0
	for row := range height {
		for col := range width {
			if hasTurd[row][col] {
				turds++
				continue
			}
			if isRevealed(row, col) {
				revealedSafe++
			}
		}
	}

	if turds >= width*height {
		return false
	}
	return revealedSafe == width*height-turds
}

// placeTurds randomly places turds on the board, returning their positions.
// Invalid configurations return nil instead of looping forever or panicking.
func placeTurds(width, height, turdCount int) []position {
	if width <= 0 || height <= 0 || turdCount < 0 || turdCount >= width*height {
		return nil
	}

	positions := make([]position, 0, turdCount)
	placed := make(map[position]bool)

	for len(positions) < turdCount {
		pos := position{rand.Intn(height), rand.Intn(width)}
		if !placed[pos] {
			placed[pos] = true
			positions = append(positions, pos)
		}
	}
	return positions
}

// relocateTurd finds a new random position for a turd, avoiding the given
// position and any existing turd positions. If no valid position exists it
// returns the avoided position; callers guarantee at least one alternative.
func relocateTurd(width, height int, avoidRow, avoidCol int, hasTurd func(row, col int) bool) (int, int) {
	var candidates []position
	for row := range height {
		for col := range width {
			if (row != avoidRow || col != avoidCol) && !hasTurd(row, col) {
				candidates = append(candidates, position{row, col})
			}
		}
	}
	if len(candidates) == 0 {
		return avoidRow, avoidCol
	}

	chosen := candidates[rand.Intn(len(candidates))]
	return chosen.row, chosen.col
}

// floodFill returns all cells that should be revealed starting from the given
// position. Empty cells spread to their neighbors; numbered cells are included
// but do not spread further.
func floodFill(
	hasTurd [][]bool,
	adjacentTurds [][]int,
	startRow, startCol int,
	isRevealed func(row, col int) bool,
	isFlagged func(row, col int) bool,
) []position {
	height := len(hasTurd)
	if height == 0 || len(adjacentTurds) != height {
		return nil
	}
	width := len(hasTurd[0])

	visited := make([][]bool, height)
	for i := range visited {
		visited[i] = make([]bool, width)
	}

	toReveal := make([]position, 0, width*height/4)
	queue := []position{{row: startRow, col: startCol}}

	for head := 0; head < len(queue); head++ {
		pos := queue[head]
		if pos.row < 0 || pos.row >= height || pos.col < 0 || pos.col >= width {
			continue
		}
		if visited[pos.row][pos.col] {
			continue
		}
		visited[pos.row][pos.col] = true

		if hasTurd[pos.row][pos.col] || isRevealed(pos.row, pos.col) || isFlagged(pos.row, pos.col) {
			continue
		}

		toReveal = append(toReveal, pos)
		if adjacentTurds[pos.row][pos.col] != 0 {
			continue
		}

		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				nr, nc := pos.row+dr, pos.col+dc
				if nr >= 0 && nr < height && nc >= 0 && nc < width && !visited[nr][nc] {
					queue = append(queue, position{nr, nc})
				}
			}
		}
	}

	return toReveal
}
