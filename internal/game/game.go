package game

import (
	"fmt"
	"time"

	"github.com/jdow/turdsweeper/internal/board"
	"github.com/jdow/turdsweeper/internal/cell"
	"github.com/jdow/turdsweeper/internal/mode"
	"github.com/jdow/turdsweeper/internal/resources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Game is the central orchestrator that owns all game components.
// It manages the game lifecycle, handles user interactions, and coordinates
// between the UI components (cells, board, mode selector).
type Game struct {
	// UI components
	cells [][]*cell.Cell
	board *board.Board
	mode  *mode.ModeSelector

	// Game data (parallel to cell grid)
	hasTurd       [][]bool
	adjacentTurds [][]int

	// State
	state     *state
	stopTimer chan struct{}
	window    fyne.Window
	container fyne.CanvasObject
}

// NewGame creates a new game instance.
func NewGame(window fyne.Window) *Game {
	g := &Game{
		window: window,
	}

	// Create mode selector with callback to start new games.
	g.mode = mode.NewModeSelector(window, func(width, height, turdCount int) {
		g.startNewGame(width, height, turdCount)
	})

	return g
}

// Container returns the game's UI container.
func (g *Game) Container() fyne.CanvasObject {
	return g.container
}

// StartInitialGame starts the first game with default settings.
func (g *Game) StartInitialGame() {
	g.mode.StartInitialGame()
}

// startNewGame initializes a new game with the given settings.
func (g *Game) startNewGame(width, height, turdCount int) {
	if width <= 0 || height <= 0 || turdCount < 0 || turdCount >= width*height {
		return
	}

	// Stop any running timer.
	g.stopGameTimer()

	// Initialize game state.
	g.state = newState(width, height, turdCount)

	// Initialize game data arrays.
	g.hasTurd = make([][]bool, height)
	g.adjacentTurds = make([][]int, height)
	for row := range height {
		g.hasTurd[row] = make([]bool, width)
		g.adjacentTurds[row] = make([]int, width)
	}

	// Place turds.
	for _, pos := range placeTurds(width, height, turdCount) {
		g.hasTurd[pos.row][pos.col] = true
	}

	// Calculate adjacent turd counts.
	g.calculateAdjacentTurds()

	// Create cells.
	g.cells = make([][]*cell.Cell, height)
	cellObjects := make([][]fyne.CanvasObject, height)
	for row := range height {
		g.cells[row] = make([]*cell.Cell, width)
		cellObjects[row] = make([]fyne.CanvasObject, width)
		for col := range width {
			c := cell.NewCell()
			g.wireCell(c, row, col)
			g.cells[row][col] = c
			cellObjects[row][col] = c
		}
	}

	// Create board.
	g.board = board.NewBoard(cellObjects, turdCount)
	g.board.OnNewGame = func() {
		w, h, t := g.mode.Settings()
		g.startNewGame(w, h, t)
	}

	// Build container.
	g.container = container.NewBorder(g.mode.Container(), nil, nil, nil, g.board.Container())
	g.window.SetContent(g.container)
}

// wireCell sets up the callbacks for a cell.
func (g *Game) wireCell(c *cell.Cell, row, col int) {
	c.OnLeftClick = func() {
		g.handleCellLeftClick(row, col)
	}
	c.OnRightClick = func(newState int) {
		g.handleCellRightClick(row, col, newState)
	}
}

// handleCellLeftClick handles a left click on a cell.
func (g *Game) handleCellLeftClick(row, col int) {
	// Ignore clicks after game over.
	if g.state.over {
		return
	}

	c := g.cells[row][col]

	// Ignore clicks on revealed or flagged cells.
	if c.IsRevealed() || c.State() == cell.FlagState {
		return
	}

	// First click logic.
	if !g.state.started {
		// If first click is on a turd, relocate it.
		if g.hasTurd[row][col] {
			g.relocateTurd(row, col)
		}
		g.state.start()

		stop := make(chan struct{})
		g.stopTimer = stop
		go g.runTimer(stop, g.board, g.state)
	}

	// Reveal the cell.
	g.reveal(row, col)
}

// handleCellRightClick handles a right click (flag cycle) on a cell.
func (g *Game) handleCellRightClick(row, col int, newState int) {
	// Ignore clicks after game over.
	if g.state.over {
		return
	}

	// Update flag count based on state change.
	c := g.cells[row][col]
	oldState := c.State()

	// Update the cell's icon based on new state.
	switch newState {
	case cell.FlagState:
		c.SetIcon(resources.FlagIcon)
		g.state.incrementFlags()
	case cell.MaybeState:
		c.SetIcon(resources.MaybeIcon)
		g.state.decrementFlags()
	case cell.BlankState:
		c.SetIcon(nil)
		// Only decrement if coming from flag state (already decremented in MaybeState transition).
		if oldState == cell.FlagState {
			g.state.decrementFlags()
		}
	}

	g.board.SetFlags(g.state.flagsPlaced, g.state.turdCount)
}

// reveal reveals a cell and handles the consequences.
func (g *Game) reveal(row, col int) {
	c := g.cells[row][col]

	// If it's a turd, game over.
	if g.hasTurd[row][col] {
		c.RevealWithIcon(resources.SadIcon)
		g.gameOver(false)
		return
	}

	// Get cells to reveal via flood-fill.
	toReveal := floodFill(
		g.hasTurd,
		g.adjacentTurds,
		row,
		col,
		g.isRevealed,
		g.isFlagged,
	)

	// Reveal all cells in the flood-fill result.
	for _, pos := range toReveal {
		g.revealCell(pos.row, pos.col)
	}

	// Check for win.
	g.checkWin()
}

// revealCell reveals a single cell and sets its icon.
func (g *Game) revealCell(row, col int) {
	c := g.cells[row][col]
	if c.IsRevealed() {
		return
	}

	// Set icon based on adjacent turd count.
	var icon fyne.Resource
	if g.adjacentTurds[row][col] > 0 {
		icon = g.getNumberIcon(g.adjacentTurds[row][col])
	}
	c.RevealWithIcon(icon)
}

// getNumberIcon returns the icon for a given adjacent turd count.
func (g *Game) getNumberIcon(count int) fyne.Resource {
	switch count {
	case 1:
		return resources.OneIcon
	case 2:
		return resources.TwoIcon
	case 3:
		return resources.ThreeIcon
	case 4:
		return resources.FourIcon
	case 5:
		return resources.FiveIcon
	case 6:
		return resources.SixIcon
	case 7:
		return resources.SevenIcon
	case 8:
		return resources.EightIcon
	default:
		return nil
	}
}

// checkWin checks if the player has won.
func (g *Game) checkWin() {
	if checkWin(g.hasTurd, g.isRevealed) {
		g.gameOver(true)
	}
}

// gameOver handles the end of the game.
func (g *Game) gameOver(won bool) {
	g.state.end()
	g.stopGameTimer()

	// Reveal all cells (shows check/fail for flags).
	g.revealAll(won)

	elapsed := g.state.elapsedSeconds()
	if won {
		g.board.SetTimerText(fmt.Sprintf("WIN! Time: %d", elapsed))
	} else {
		g.board.SetTimerText(fmt.Sprintf("LOST! Time: %d", elapsed))
	}
}

// revealAll reveals all cells (used on game over).
func (g *Game) revealAll(won bool) {
	// Batch all state changes without refreshing.
	for row := range g.cells {
		for col := range g.cells[row] {
			c := g.cells[row][col]
			if !c.IsRevealed() {
				var icon fyne.Resource

				// Check if this cell was flagged.
				wasFlagged := c.State() == cell.FlagState

				if g.hasTurd[row][col] {
					if won {
						// On win: all turds show as green check (found them all!)
						icon = resources.CheckIcon
					} else if wasFlagged {
						// On loss: correctly flagged turds show as green check.
						icon = resources.CheckIcon
					} else {
						// On loss: unflagged turds show as sad face.
						icon = resources.SadIcon
					}
				} else if wasFlagged {
					// Flagged a non-turd cell - wrong!
					icon = resources.FailIcon
				} else if g.adjacentTurds[row][col] > 0 {
					icon = g.getNumberIcon(g.adjacentTurds[row][col])
				}

				c.RevealWithIconNoRefresh(icon)
			}
		}
	}

	// Single refresh for the entire grid.
	g.board.RefreshGrid()
}

// relocateTurd moves a turd from the given position to a new random position.
func (g *Game) relocateTurd(row, col int) {
	g.hasTurd[row][col] = false
	newRow, newCol := relocateTurd(
		g.state.width, g.state.height,
		row, col,
		func(r, c int) bool { return g.hasTurd[r][c] },
	)
	g.hasTurd[newRow][newCol] = true
	g.calculateAdjacentTurds()
}

// calculateAdjacentTurds recalculates adjacent turd counts for all cells.
func (g *Game) calculateAdjacentTurds() {
	for row := range g.state.height {
		for col := range g.state.width {
			if !g.hasTurd[row][col] {
				g.adjacentTurds[row][col] = countAdjacentTurds(g.hasTurd, row, col)
			}
		}
	}
}

// isRevealed reports whether the cell at (row, col) is revealed.
func (g *Game) isRevealed(row, col int) bool {
	return g.cells[row][col].IsRevealed()
}

// isFlagged reports whether the cell at (row, col) is flagged.
func (g *Game) isFlagged(row, col int) bool {
	return g.cells[row][col].State() == cell.FlagState
}

// stopGameTimer stops the timer goroutine, if one is running.
func (g *Game) stopGameTimer() {
	if g.stopTimer != nil {
		close(g.stopTimer)
		g.stopTimer = nil
	}
}

// runTimer updates the timer display every second. All mutable values it needs
// are passed in so it never reads fields that the UI goroutine can replace.
func (g *Game) runTimer(stop <-chan struct{}, b *board.Board, s *state) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			fyne.Do(func() {
				b.SetTimer(s.elapsedSeconds())
			})
		}
	}
}
