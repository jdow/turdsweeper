package game

import (
	"testing"
)

func boolGrid(width, height int, turds ...position) [][]bool {
	grid := make([][]bool, height)
	for row := range grid {
		grid[row] = make([]bool, width)
	}
	for _, p := range turds {
		grid[p.row][p.col] = true
	}
	return grid
}

func never(row, col int) bool { return false }

func samePositions(got, want []position) bool {
	if len(got) != len(want) {
		return false
	}
	seen := make(map[position]bool, len(got))
	for _, p := range got {
		seen[p] = true
	}
	for _, p := range want {
		if !seen[p] {
			return false
		}
	}
	return true
}

func TestCountAdjacentTurds(t *testing.T) {
	tests := []struct {
		name string
		grid [][]bool
		row  int
		col  int
		want int
	}{
		{"empty grid", [][]bool{}, 0, 0, 0},
		{"single turd corner", boolGrid(3, 3, position{1, 1}), 0, 0, 1},
		{"adjacent edge", boolGrid(3, 3, position{1, 1}), 0, 1, 1},
		{"turds cell skips itself", boolGrid(3, 3, position{1, 1}), 1, 1, 0},
		{"two neighbors", boolGrid(3, 3, position{0, 0}, position{2, 2}), 1, 1, 2},
		{"out of bounds", boolGrid(3, 3, position{0, 0}), -1, -1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countAdjacentTurds(tt.grid, tt.row, tt.col); got != tt.want {
				t.Errorf("countAdjacentTurds() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckWin(t *testing.T) {
	hasTurd := boolGrid(2, 2, position{1, 1})

	tests := []struct {
		name     string
		grid     [][]bool
		revealed map[position]bool
		want     bool
	}{
		{
			name:     "all safe cells revealed",
			grid:     hasTurd,
			revealed: map[position]bool{{0, 0}: true, {0, 1}: true, {1, 0}: true},
			want:     true,
		},
		{
			name:     "one safe cell missing",
			grid:     hasTurd,
			revealed: map[position]bool{{0, 0}: true, {0, 1}: true},
			want:     false,
		},
		{
			name:     "revealed turd does not count",
			grid:     hasTurd,
			revealed: map[position]bool{{0, 0}: true, {0, 1}: true, {1, 0}: true, {1, 1}: true},
			want:     true,
		},
		{
			name:     "no safe cells",
			grid:     boolGrid(2, 2, position{0, 0}, position{0, 1}, position{1, 0}, position{1, 1}),
			revealed: map[position]bool{},
			want:     false,
		},
		{
			name:     "empty grid",
			grid:     [][]bool{},
			revealed: map[position]bool{},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isRevealed := func(row, col int) bool { return tt.revealed[position{row, col}] }
			if got := checkWin(tt.grid, isRevealed); got != tt.want {
				t.Errorf("checkWin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlaceTurds(t *testing.T) {
	positions := placeTurds(9, 9, 10)
	if len(positions) != 10 {
		t.Fatalf("placeTurds() returned %d positions, want 10", len(positions))
	}

	seen := make(map[position]bool)
	for _, p := range positions {
		if p.row < 0 || p.row >= 9 || p.col < 0 || p.col >= 9 {
			t.Errorf("position %v out of bounds", p)
		}
		if seen[p] {
			t.Errorf("duplicate position %v", p)
		}
		seen[p] = true
	}

	invalid := []struct {
		name                 string
		width, height, count int
	}{
		{"zero width", 0, 9, 1},
		{"negative height", 9, -1, 1},
		{"negative count", 9, 9, -1},
		{"all cells", 3, 3, 9},
		{"too many", 3, 3, 10},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			if got := placeTurds(tt.width, tt.height, tt.count); got != nil {
				t.Errorf("placeTurds() = %v, want nil", got)
			}
		})
	}
}

func TestRelocateTurd(t *testing.T) {
	hasTurd := func(row, col int) bool {
		switch (position{row, col}) {
		case position{0, 0}, position{0, 1}, position{1, 0}:
			return true
		default:
			return false
		}
	}

	for range 50 {
		row, col := relocateTurd(3, 3, 2, 2, hasTurd)
		if row == 2 && col == 2 {
			t.Fatal("relocateTurd returned the avoided position")
		}
		if hasTurd(row, col) {
			t.Fatalf("relocateTurd returned occupied position (%d, %d)", row, col)
		}
	}

	allFull := func(int, int) bool { return true }
	row, col := relocateTurd(2, 2, 1, 1, allFull)
	if row != 1 || col != 1 {
		t.Errorf("fallback = (%d, %d), want (1, 1)", row, col)
	}
}

func TestFloodFill(t *testing.T) {
	hasTurd := boolGrid(3, 3, position{2, 2})
	adjacent := make([][]int, 3)
	for row := range 3 {
		adjacent[row] = make([]int, 3)
		for col := range 3 {
			if !hasTurd[row][col] {
				adjacent[row][col] = countAdjacentTurds(hasTurd, row, col)
			}
		}
	}

	tests := []struct {
		name     string
		start    position
		flagged  map[position]bool
		revealed map[position]bool
		want     []position
	}{
		{
			name:  "spreads through empty cells",
			start: position{0, 0},
			want: []position{
				{0, 0}, {0, 1}, {0, 2},
				{1, 0}, {1, 1}, {1, 2},
				{2, 0}, {2, 1},
			},
		},
		{
			name:    "flagged cell is not revealed",
			start:   position{0, 0},
			flagged: map[position]bool{{1, 0}: true},
			want: []position{
				{0, 0}, {0, 1}, {0, 2},
				{1, 1}, {1, 2},
			},
		},
		{
			name:     "already revealed cell does not spread",
			start:    position{0, 0},
			revealed: map[position]bool{{0, 1}: true},
			want: []position{
				{0, 0}, {1, 0}, {1, 1}, {2, 0}, {2, 1},
			},
		},
		{
			name:  "numbered start does not spread",
			start: position{1, 1},
			want:  []position{{1, 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flagged := tt.flagged
			if flagged == nil {
				flagged = map[position]bool{}
			}
			revealed := tt.revealed
			if revealed == nil {
				revealed = map[position]bool{}
			}

			got := floodFill(
				hasTurd,
				adjacent,
				tt.start.row,
				tt.start.col,
				func(row, col int) bool { return revealed[position{row, col}] },
				func(row, col int) bool { return flagged[position{row, col}] },
			)

			if !samePositions(got, tt.want) {
				t.Errorf("floodFill() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFloodFillInvalidGrids(t *testing.T) {
	if got := floodFill([][]bool{}, [][]int{}, 0, 0, never, never); got != nil {
		t.Errorf("empty grid: got %v, want nil", got)
	}
	if got := floodFill(boolGrid(2, 2), [][]int{}, 0, 0, never, never); got != nil {
		t.Errorf("mismatched adjacency grid: got %v, want nil", got)
	}
}
