package board_test

import (
	"os"
	"testing"

	"github.com/jdow/turdsweeper/internal/board"
	"github.com/jdow/turdsweeper/internal/cell"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	// Initialize Fyne test app before running tests.
	test.NewApp()
	os.Exit(m.Run())
}

// createTestCells creates a grid of test cells.
func createTestCells(width, height int) [][]fyne.CanvasObject {
	cells := make([][]fyne.CanvasObject, height)
	for row := range height {
		cells[row] = make([]fyne.CanvasObject, width)
		for col := range width {
			cells[row][col] = cell.NewCell()
		}
	}
	return cells
}

func TestNewBoard(t *testing.T) {
	tests := []struct {
		name      string
		width     int
		height    int
		turdCount int
	}{
		{"small board", 5, 5, 3},
		{"medium board", 9, 9, 10},
		{"large board", 16, 16, 40},
		{"wide board", 30, 16, 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cells := createTestCells(tt.width, tt.height)
			b := board.NewBoard(cells, tt.turdCount)

			if b == nil {
				t.Fatal("NewBoard returned nil")
			}
			if b.Container() == nil {
				t.Error("Container() returned nil")
			}
		})
	}
}

func TestBoardContainer(t *testing.T) {
	cells := createTestCells(9, 9)
	b := board.NewBoard(cells, 10)

	container := b.Container()
	if container == nil {
		t.Fatal("Container() returned nil")
	}

	minSize := container.MinSize()
	if minSize.Width <= 0 || minSize.Height <= 0 {
		t.Errorf("Container has invalid min size: %v", minSize)
	}
}

func TestBoardSetTimer(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	b.SetTimer(0)
	b.SetTimer(10)
	b.SetTimer(999)
}

func TestBoardSetTimerText(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	b.SetTimerText("WIN! Time: 42")
	b.SetTimerText("Time: 0")
}

func TestBoardSetFlags(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 10)

	b.SetFlags(0, 10)
	b.SetFlags(5, 10)
	b.SetFlags(10, 10)
}

// findStatusBar returns the status bar from a board container.
func findStatusBar(t *testing.T, container fyne.CanvasObject) *fyne.Container {
	t.Helper()

	borderContainer, ok := container.(*fyne.Container)
	if !ok {
		t.Fatal("Board container is not a fyne.Container")
	}

	for _, obj := range borderContainer.Objects {
		if c, ok := obj.(*fyne.Container); ok && len(c.Objects) == 3 {
			return c
		}
	}
	t.Fatal("Could not find status bar")
	return nil
}

func TestBoardOnNewGameCallback(t *testing.T) {
	b := board.NewBoard(createTestCells(5, 5), 3)

	callCount := 0
	b.OnNewGame = func() { callCount++ }

	statusBar := findStatusBar(t, b.Container())
	newGameBtn := statusBar.Objects[0]
	test.Tap(newGameBtn.(fyne.Tappable))

	if callCount != 1 {
		t.Errorf("OnNewGame called %d times, want 1", callCount)
	}
}

func TestBoardOnNewGameNilCallback(t *testing.T) {
	b := board.NewBoard(createTestCells(5, 5), 3)

	statusBar := findStatusBar(t, b.Container())
	newGameBtn := statusBar.Objects[0]

	// Should not panic when callback is nil.
	test.Tap(newGameBtn.(fyne.Tappable))
}

func TestMultipleBoardCreation(t *testing.T) {
	boards := make([]*board.Board, 10)

	for i := range 10 {
		boards[i] = board.NewBoard(createTestCells(9, 9), 10)
		if boards[i] == nil {
			t.Fatalf("Failed to create board %d", i)
		}
	}

	for i := range 10 {
		if boards[i].Container() == nil {
			t.Fatalf("Board %d has nil container", i)
		}
	}
}

func BenchmarkNewBoard(b *testing.B) {
	for range b.N {
		board.NewBoard(createTestCells(9, 9), 10)
	}
}
