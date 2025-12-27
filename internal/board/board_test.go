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
	// Initialize Fyne test app before running tests
	test.NewApp()
	os.Exit(m.Run())
}

// createTestCells creates a grid of test cells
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

			container := b.Container()
			if container == nil {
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

	// Container should have a minimum size
	minSize := container.MinSize()
	if minSize.Width <= 0 || minSize.Height <= 0 {
		t.Errorf("Container has invalid min size: %v", minSize)
	}
}

func TestBoardSetTimer(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	// Should not panic
	b.SetTimer(0)
	b.SetTimer(10)
	b.SetTimer(999)
}

func TestBoardSetTimerText(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	// Should not panic
	b.SetTimerText("WIN! Time: 42")
	b.SetTimerText("Time: 0")
}

func TestBoardSetFlags(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 10)

	// Should not panic
	b.SetFlags(0, 10)
	b.SetFlags(5, 10)
	b.SetFlags(10, 10)
}

func TestBoardSetTurds(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 10)

	// Should not panic
	b.SetTurds(10)
	b.SetTurds(0)
	b.SetTurds(99)
}

func TestBoardOnNewGameCallback(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	callCount := 0
	b.OnNewGame = func() { callCount++ }

	container := b.Container()
	if container == nil {
		t.Fatal("Container() returned nil")
	}

	// Find the New Game button and tap it
	// Container is a Border layout with status bar at top
	// Border layout objects: [0]=top (status bar), [1]=center (grid)
	borderContainer := container.(*fyne.Container)

	// Find the status bar (the HBox container with 4 items including the button)
	var statusBar *fyne.Container
	for _, obj := range borderContainer.Objects {
		if c, ok := obj.(*fyne.Container); ok {
			// Status bar has 4 items: button, turdLabel, flagLabel, timerLabel
			if len(c.Objects) == 4 {
				statusBar = c
				break
			}
		}
	}
	if statusBar == nil {
		t.Fatal("Could not find status bar")
	}

	newGameBtn := statusBar.Objects[0]
	test.Tap(newGameBtn.(fyne.Tappable))

	if callCount != 1 {
		t.Errorf("OnNewGame called %d times, want 1", callCount)
	}
}

func TestBoardOnNewGameNilCallback(t *testing.T) {
	cells := createTestCells(5, 5)
	b := board.NewBoard(cells, 3)

	// Leave OnNewGame as nil
	container := b.Container()

	borderContainer := container.(*fyne.Container)

	// Find the status bar
	var statusBar *fyne.Container
	for _, obj := range borderContainer.Objects {
		if c, ok := obj.(*fyne.Container); ok {
			if len(c.Objects) == 4 {
				statusBar = c
				break
			}
		}
	}
	if statusBar == nil {
		t.Fatal("Could not find status bar")
	}

	newGameBtn := statusBar.Objects[0]

	// Should not panic when callback is nil
	test.Tap(newGameBtn.(fyne.Tappable))
}

func TestMultipleBoardCreation(t *testing.T) {
	// Test that we can create multiple boards without issues
	boards := make([]*board.Board, 10)

	for i := range 10 {
		cells := createTestCells(9, 9)
		boards[i] = board.NewBoard(cells, 10)
		if boards[i] == nil {
			t.Fatalf("Failed to create board %d", i)
		}
	}

	// Each board should have its own container
	for i := range 10 {
		container := boards[i].Container()
		if container == nil {
			t.Fatalf("Board %d has nil container", i)
		}
	}
}

func BenchmarkNewBoard(b *testing.B) {
	for range b.N {
		cells := createTestCells(9, 9)
		board.NewBoard(cells, 10)
	}
}
