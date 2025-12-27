package cell_test

import (
	"os"
	"testing"

	"github.com/jdow/turdsweeper/internal/cell"
	"github.com/jdow/turdsweeper/internal/resources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	// Initialize Fyne test app before running tests
	test.NewApp()
	os.Exit(m.Run())
}

func TestNewCell(t *testing.T) {
	c := cell.NewCell()

	if c == nil {
		t.Fatal("NewCell returned nil")
	}

	// Cell should start unrevealed
	if c.IsRevealed() {
		t.Error("New cell should not be revealed")
	}

	// Cell should start in blank state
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

	// Renderer should return objects
	objects := renderer.Objects()
	if len(objects) == 0 {
		t.Error("Renderer has no objects")
	}

	// Renderer min size should match cell
	minSize := renderer.MinSize()
	if minSize.Width != 40 || minSize.Height != 40 {
		t.Errorf("Renderer has unexpected min size: got %v, want 40x40", minSize)
	}
}

func TestCellRendererLayout(t *testing.T) {
	c := cell.NewCell()
	renderer := c.CreateRenderer()

	// Layout should not panic
	renderer.Layout(fyne.NewSize(50, 50))
	renderer.Refresh()
	renderer.Destroy()
}

func TestCellSetIcon(t *testing.T) {
	c := cell.NewCell()

	// Set icon
	c.SetIcon(resources.FlagIcon)

	// Set nil icon
	c.SetIcon(nil)

	// Set another icon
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

	// State should be reset to blank when revealed
	if c.State() != cell.BlankState {
		t.Errorf("Revealed cell state = %d, want BlankState", c.State())
	}

	c.SetRevealed(false)

	if c.IsRevealed() {
		t.Error("Cell should be unrevealed after SetRevealed(false)")
	}
}

func TestCellReset(t *testing.T) {
	c := cell.NewCell()

	// Modify the cell
	c.SetRevealed(true)
	c.SetIcon(resources.FlagIcon)

	// Reset it
	c.Reset()

	if c.IsRevealed() {
		t.Error("Cell should be unrevealed after Reset")
	}
	if c.State() != cell.BlankState {
		t.Errorf("Cell state after Reset = %d, want BlankState", c.State())
	}
}

func TestCellLeftClickCallback(t *testing.T) {
	c := cell.NewCell()

	callCount := 0
	c.OnLeftClick = func() { callCount++ }

	primaryEvent := &desktop.MouseEvent{
		Button: desktop.MouseButtonPrimary,
	}
	c.MouseDown(primaryEvent)

	if callCount != 1 {
		t.Errorf("OnLeftClick called %d times, want 1", callCount)
	}
}

func TestCellLeftClickNoCallback(t *testing.T) {
	c := cell.NewCell()
	// OnLeftClick is nil

	primaryEvent := &desktop.MouseEvent{
		Button: desktop.MouseButtonPrimary,
	}

	// Should not panic
	c.MouseDown(primaryEvent)
}

func TestCellRightClickCycleState(t *testing.T) {
	c := cell.NewCell()

	states := []int{}
	c.OnRightClick = func(newState int) {
		states = append(states, newState)
	}

	secondaryEvent := &desktop.MouseEvent{
		Button: desktop.MouseButtonSecondary,
	}

	// Blank -> Flag
	c.MouseDown(secondaryEvent)
	if c.State() != cell.FlagState {
		t.Errorf("After first right-click, state = %d, want FlagState", c.State())
	}

	// Flag -> Maybe
	c.MouseDown(secondaryEvent)
	if c.State() != cell.MaybeState {
		t.Errorf("After second right-click, state = %d, want MaybeState", c.State())
	}

	// Maybe -> Blank
	c.MouseDown(secondaryEvent)
	if c.State() != cell.BlankState {
		t.Errorf("After third right-click, state = %d, want BlankState", c.State())
	}

	// Verify callbacks were called with correct states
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
	c.OnRightClick = func(newState int) { callCount++ }

	secondaryEvent := &desktop.MouseEvent{
		Button: desktop.MouseButtonSecondary,
	}
	c.MouseDown(secondaryEvent)

	// State should not change on revealed cell
	if c.State() != cell.BlankState {
		t.Errorf("Revealed cell state changed to %d, should stay BlankState", c.State())
	}
	if callCount != 0 {
		t.Errorf("OnRightClick called %d times on revealed cell, want 0", callCount)
	}
}

func TestCellMouseUp(t *testing.T) {
	c := cell.NewCell()

	// MouseUp should not panic (it's a no-op)
	event := &desktop.MouseEvent{
		Button: desktop.MouseButtonPrimary,
	}
	c.MouseUp(event)
}

func TestCellUnknownButton(t *testing.T) {
	c := cell.NewCell()

	callCount := 0
	c.OnLeftClick = func() { callCount++ }
	c.OnRightClick = func(newState int) { callCount++ }

	// Test with middle button (neither primary nor secondary)
	event := &desktop.MouseEvent{
		Button: desktop.MouseButtonTertiary,
	}
	c.MouseDown(event)

	// Should not trigger any callbacks
	if callCount != 0 {
		t.Errorf("Unknown button triggered %d callbacks, want 0", callCount)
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
