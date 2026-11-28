package cell_test

import (
	"os"
	"testing"

	"github.com/jdow/turdsweeper/internal/cell"
	"github.com/jdow/turdsweeper/internal/resources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	// Initialize Fyne test app before running tests.
	test.NewApp()
	os.Exit(m.Run())
}

func TestNewCell(t *testing.T) {
	c := cell.NewCell()

	if c == nil {
		t.Fatal("NewCell returned nil")
	}
	if c.IsRevealed() {
		t.Error("New cell should not be revealed")
	}
	if c.State() != cell.BlankState {
		t.Errorf("New cell state = %d, want BlankState", c.State())
	}
}

func TestCellMinSize(t *testing.T) {
	c := cell.NewCell()
	minSize := c.MinSize()

	expectedSize := fyne.NewSize(40, 40)
	if minSize != expectedSize {
		t.Errorf("Cell MinSize() = %v, want %v", minSize, expectedSize)
	}
}

func TestCellCreateRenderer(t *testing.T) {
	c := cell.NewCell()
	renderer := c.CreateRenderer()

	if renderer == nil {
		t.Fatal("CreateRenderer returned nil")
	}

	objects := renderer.Objects()
	if len(objects) == 0 {
		t.Error("Renderer has no objects")
	}

	minSize := renderer.MinSize()
	if minSize.Width != 40 || minSize.Height != 40 {
		t.Errorf("Renderer has unexpected min size: got %v, want 40x40", minSize)
	}
}

func TestCellRendererLayout(t *testing.T) {
	c := cell.NewCell()
	renderer := c.CreateRenderer()

	renderer.Layout(fyne.NewSize(50, 50))
	renderer.Refresh()
	renderer.Destroy()
}

func TestCellSetIcon(t *testing.T) {
	c := cell.NewCell()

	c.SetIcon(resources.FlagIcon)
	c.SetIcon(nil)
	c.SetIcon(resources.SadIcon)
}

func TestCellSetRevealed(t *testing.T) {
	c := cell.NewCell()

	if c.IsRevealed() {
		t.Error("Cell should start unrevealed")
	}

	c.SetRevealed(true)

	if !c.IsRevealed() {
		t.Error("Cell should be revealed after SetRevealed(true)")
	}
	if c.State() != cell.BlankState {
		t.Errorf("Revealed cell state = %d, want BlankState", c.State())
	}

	c.SetRevealed(false)

	if c.IsRevealed() {
		t.Error("Cell should be unrevealed after SetRevealed(false)")
	}
}

func TestCellLeftClickCallback(t *testing.T) {
	c := cell.NewCell()

	callCount := 0
	c.OnLeftClick = func() { callCount++ }

	test.Tap(c)

	if callCount != 1 {
		t.Errorf("OnLeftClick called %d times, want 1", callCount)
	}
}

func TestCellLeftClickNoCallback(t *testing.T) {
	c := cell.NewCell()

	// Should not panic without a callback.
	test.Tap(c)
}

func TestCellRightClickCycleState(t *testing.T) {
	c := cell.NewCell()

	states := []int{}
	c.OnRightClick = func(newState int) {
		states = append(states, newState)
	}

	test.TapSecondary(c)
	if c.State() != cell.FlagState {
		t.Errorf("After first right-click, state = %d, want FlagState", c.State())
	}

	test.TapSecondary(c)
	if c.State() != cell.MaybeState {
		t.Errorf("After second right-click, state = %d, want MaybeState", c.State())
	}

	test.TapSecondary(c)
	if c.State() != cell.BlankState {
		t.Errorf("After third right-click, state = %d, want BlankState", c.State())
	}

	expectedStates := []int{cell.FlagState, cell.MaybeState, cell.BlankState}
	if len(states) != len(expectedStates) {
		t.Fatalf("OnRightClick called %d times, want %d", len(states), len(expectedStates))
	}
	for i, expected := range expectedStates {
		if states[i] != expected {
			t.Errorf("Callback %d got state %d, want %d", i, states[i], expected)
		}
	}
}

func TestCellRightClickOnRevealedCell(t *testing.T) {
	c := cell.NewCell()
	c.SetRevealed(true)

	callCount := 0
	c.OnRightClick = func(int) { callCount++ }

	test.TapSecondary(c)

	if c.State() != cell.BlankState {
		t.Errorf("Revealed cell state changed to %d, should stay BlankState", c.State())
	}
	if callCount != 0 {
		t.Errorf("OnRightClick called %d times on revealed cell, want 0", callCount)
	}
}

func BenchmarkNewCell(b *testing.B) {
	for range b.N {
		cell.NewCell()
	}
}

func BenchmarkCellSetRevealed(b *testing.B) {
	c := cell.NewCell()
	b.ResetTimer()

	for range b.N {
		c.SetRevealed(true)
		c.SetRevealed(false)
	}
}
