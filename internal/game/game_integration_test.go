package game

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func newTestGame(t *testing.T, width, height, turdCount int, turds ...position) *Game {
	t.Helper()

	a := test.NewApp()
	w := a.NewWindow("Test")
	g := NewGame(w)
	g.startNewGame(width, height, turdCount)

	// Override the random layout with a deterministic one.
	g.hasTurd = boolGrid(width, height, turds...)
	g.calculateAdjacentTurds()

	t.Cleanup(func() {
		g.stopGameTimer()
		a.Quit()
	})

	return g
}

func countTurds(g *Game) int {
	count := 0
	for row := range g.hasTurd {
		for col := range g.hasTurd[row] {
			if g.hasTurd[row][col] {
				count++
			}
		}
	}
	return count
}

func TestStartNewGameRejectsInvalidSettings(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{4, 4})
	before := g.state

	invalid := []struct {
		width, height, turdCount int
	}{
		{0, 5, 1},
		{5, 0, 1},
		{5, 5, -1},
		{5, 5, 25},
	}
	for _, settings := range invalid {
		g.startNewGame(settings.width, settings.height, settings.turdCount)
		if g.state != before {
			t.Fatalf("startNewGame(%d, %d, %d) replaced the current game",
				settings.width, settings.height, settings.turdCount)
		}
	}
}

func TestFirstClickRelocatesTurd(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{0, 0})

	g.handleCellLeftClick(0, 0)

	if g.hasTurd[0][0] {
		t.Error("first click was on a turd and it was not relocated")
	}
	if countTurds(g) != 1 {
		t.Errorf("turds after relocation = %d, want 1", countTurds(g))
	}
	if !g.cells[0][0].IsRevealed() {
		t.Error("first-clicked cell was not revealed")
	}
	if !g.state.started {
		t.Error("first click did not start the game")
	}
	// With one turd the first click may clear the whole board and win, which
	// correctly stops the timer immediately.
	if !g.state.over && g.stopTimer == nil {
		t.Error("first click did not start the timer")
	}
}

func TestFlagCycleUpdatesCounter(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{4, 4})
	c := g.cells[0][0]

	test.TapSecondary(c)
	if g.state.flagsPlaced != 1 {
		t.Errorf("flags after first right-click = %d, want 1", g.state.flagsPlaced)
	}

	test.TapSecondary(c)
	if g.state.flagsPlaced != 0 {
		t.Errorf("flags after second right-click = %d, want 0", g.state.flagsPlaced)
	}

	test.TapSecondary(c)
	if g.state.flagsPlaced != 0 {
		t.Errorf("flags after third right-click = %d, want 0", g.state.flagsPlaced)
	}
}

func TestLeftClickOnFlaggedCellIsIgnored(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{4, 4})
	c := g.cells[0][0]

	test.TapSecondary(c) // flag
	test.Tap(c)          // should be ignored

	if c.IsRevealed() {
		t.Error("flagged cell was revealed")
	}
	if g.state.started {
		t.Error("game started from a click on a flagged cell")
	}
}

func TestWinFlow(t *testing.T) {
	g := newTestGame(t, 3, 3, 1, position{2, 2})

	g.handleCellLeftClick(0, 0)
	for row := range g.cells {
		for col := range g.cells[row] {
			if !g.hasTurd[row][col] && !g.cells[row][col].IsRevealed() && !g.isFlagged(row, col) {
				g.handleCellLeftClick(row, col)
			}
		}
	}

	if !g.state.over {
		t.Error("game did not end after revealing every safe cell")
	}
	if g.stopTimer != nil {
		t.Error("timer was not stopped on win")
	}
	for row := range g.cells {
		for col := range g.cells[row] {
			if !g.hasTurd[row][col] && !g.cells[row][col].IsRevealed() {
				t.Errorf("safe cell (%d, %d) was not revealed", row, col)
			}
		}
	}
}

func TestLossFlow(t *testing.T) {
	// The turd at (1,1) makes (0,0) a numbered cell, so the first click
	// reveals only that cell and does not end the game.
	g := newTestGame(t, 3, 3, 1, position{1, 1})

	g.handleCellLeftClick(0, 0)
	if g.state.over {
		t.Fatal("game ended before clicking the turd")
	}

	g.handleCellLeftClick(1, 1)

	if !g.state.over {
		t.Error("clicking a turd did not end the game")
	}
	if g.stopTimer != nil {
		t.Error("timer was not stopped on loss")
	}
	if !g.cells[1][1].IsRevealed() {
		t.Error("clicked turd was not revealed")
	}
}

func TestNewGameResetsState(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{4, 4})

	test.TapSecondary(g.cells[4][0]) // flag before the first click
	g.handleCellLeftClick(0, 0)
	oldStop := g.stopTimer

	g.startNewGame(5, 5, 1)

	select {
	case <-oldStop:
	default:
		t.Error("previous timer was not stopped")
	}
	if g.stopTimer != nil {
		t.Error("new game started with a timer already running")
	}
	if g.state.started || g.state.over || g.state.flagsPlaced != 0 {
		t.Errorf("new game state = %+v, want fresh state", g.state)
	}
	for row := range g.cells {
		for col := range g.cells[row] {
			if g.cells[row][col].IsRevealed() || g.isFlagged(row, col) {
				t.Errorf("cell (%d, %d) was not reset", row, col)
			}
		}
	}
}

func TestGameOverStopsTimer(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{1, 1})

	g.handleCellLeftClick(0, 0)
	stop := g.stopTimer

	g.gameOver(false)

	select {
	case <-stop:
	default:
		t.Error("game over did not close the timer channel")
	}
	if g.stopTimer != nil {
		t.Error("stopTimer was not cleared")
	}
}

// This flow used to race on g.stopTimer between the UI goroutine and runTimer.
func TestTimerStopsWhenStartingNewGame(t *testing.T) {
	g := newTestGame(t, 5, 5, 1, position{1, 1})

	g.handleCellLeftClick(0, 0)
	g.startNewGame(5, 5, 1)
	g.handleCellLeftClick(0, 0)
	g.gameOver(false)
}
