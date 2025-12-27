package board

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Board represents the game board UI container.
// It is a simple UI component that displays a grid of cells and status labels.
// All game logic is handled by the game package.
type Board struct {
	grid       fyne.CanvasObject
	flagLabel  *widget.Label
	turdLabel  *widget.Label
	timerLabel *widget.Label

	// Callback for new game button
	OnNewGame func()
}

// NewBoard creates a new board with the given cells grid and turd count
func NewBoard(cells [][]fyne.CanvasObject, turdCount int) *Board {
	b := &Board{
		flagLabel:  widget.NewLabel(""),
		turdLabel:  widget.NewLabel(""),
		timerLabel: widget.NewLabel(""),
	}

	// Build the grid from cells
	width := len(cells[0])
	height := len(cells)
	objects := make([]fyne.CanvasObject, 0, width*height)
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			objects = append(objects, cells[row][col])
		}
	}
	b.grid = container.New(layout.NewGridLayoutWithColumns(width), objects...)

	// Initialize labels
	b.SetFlags(0, turdCount)
	b.SetTurds(turdCount)
	b.SetTimer(0)

	return b
}

// SetTimer updates the timer display
func (b *Board) SetTimer(seconds int) {
	b.timerLabel.SetText(fmt.Sprintf("Time: %d", seconds))
}

// SetTimerText sets the timer label to arbitrary text (for win message)
func (b *Board) SetTimerText(text string) {
	b.timerLabel.SetText(text)
}

// SetFlags updates the flag count display
func (b *Board) SetFlags(placed, total int) {
	b.flagLabel.SetText(fmt.Sprintf("Flags: %d/%d", placed, total))
}

// SetTurds updates the turd count display
func (b *Board) SetTurds(count int) {
	b.turdLabel.SetText(fmt.Sprintf("Turds: %d", count))
}

// RefreshGrid refreshes the entire grid (use after batch cell updates)
func (b *Board) RefreshGrid() {
	b.grid.Refresh()
}

// Container returns the board's UI container
func (b *Board) Container() fyne.CanvasObject {
	newGameBtn := widget.NewButton("New Game", func() {
		if b.OnNewGame != nil {
			b.OnNewGame()
		}
	})
	statusBar := container.NewHBox(newGameBtn, b.turdLabel, b.flagLabel, b.timerLabel)
	return container.NewBorder(statusBar, nil, nil, nil, b.grid)
}
