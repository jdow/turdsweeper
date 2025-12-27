package game

import "math/rand"

// position represents a row/column coordinate
type position struct {
	row, col int
}

// cellData represents the data needed for game logic calculations
type cellData struct {
	hasTurd       bool
	revealed      bool
	adjacentTurds int
}

// countAdjacentTurds counts how many turds are adjacent to the cell at (row, col)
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
func countAdjacentTurds(cells [][]cellData, row, col int) int {
	height := len(cells)
	if height == 0 {
		return 0
	}
	width := len(cells[0])

	count := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			// Skip self
			if dr == 0 && dc == 0 {
				continue
			}
			r := row + dr
			c := col + dc
			// Check bounds
			if r >= 0 && r < height && c >= 0 && c < width {
				if cells[r][c].hasTurd {
					count++
				}
			}
		}
	}
	return count
}

// checkWin returns true if all non-turd cells have been revealed
func checkWin(cells [][]cellData, turdCount int) bool {
	height := len(cells)
	if height == 0 {
		return false
	}
	width := len(cells[0])

	revealedCount := 0
	for row := range height {
		for col := range width {
			cell := cells[row][col]
			if cell.revealed && !cell.hasTurd {
				revealedCount++
			}
		}
	}

	totalNonTurdCells := (width * height) - turdCount
	return revealedCount == totalNonTurdCells
}

// placeTurds randomly places turds on the board, returning the positions
func placeTurds(width, height, turdCount int) []position {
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

// relocateTurd finds a new random position for a turd, avoiding the given position
// and any existing turd positions
func relocateTurd(width, height int, avoidRow, avoidCol int, hasTurd func(row, col int) bool) (newRow, newCol int) {
	for {
		newRow = rand.Intn(height)
		newCol = rand.Intn(width)
		// Only place in an empty cell that's not the avoided position
		if !hasTurd(newRow, newCol) && (newRow != avoidRow || newCol != avoidCol) {
			return newRow, newCol
		}
	}
}

// floodFill returns all cells that should be revealed starting from the given position.
// It implements the flood-fill algorithm: when an empty cell (0 adjacent turds) is revealed,
// it spreads to all connected empty cells and stops at numbered cells (which are included
// but don't spread further).
//
// Parameters:
//   - cells: the game board data
//   - startRow, startCol: the starting position
//   - isFlagged: function to check if a cell is flagged (flagged cells are not revealed)
//
// Returns a list of positions to reveal (including the starting position if valid)
func floodFill(cells [][]cellData, startRow, startCol int, isFlagged func(row, col int) bool) []position {
	height := len(cells)
	if height == 0 {
		return nil
	}
	width := len(cells[0])

	// Use 2D slice for O(1) visited lookup instead of map
	visited := make([][]bool, height)
	for i := range visited {
		visited[i] = make([]bool, width)
	}

	// Pre-allocate with estimated capacity
	toReveal := make([]position, 0, width*height/4)

	// Use index-based queue to avoid O(n) slice reallocation on dequeue
	queue := make([]position, 0, width*height/4)
	queue = append(queue, position{startRow, startCol})
	head := 0

	for head < len(queue) {
		pos := queue[head]
		head++

		// Skip if out of bounds
		if pos.row < 0 || pos.row >= height || pos.col < 0 || pos.col >= width {
			continue
		}

		// Skip if already visited
		if visited[pos.row][pos.col] {
			continue
		}

		cell := cells[pos.row][pos.col]

		// Skip if already revealed, has turd, or is flagged
		if cell.revealed || cell.hasTurd || isFlagged(pos.row, pos.col) {
			continue
		}

		visited[pos.row][pos.col] = true
		toReveal = append(toReveal, pos)

		// Only spread to neighbors if this is an empty cell (0 adjacent turds)
		if cell.adjacentTurds == 0 {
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
	}

	return toReveal
}
