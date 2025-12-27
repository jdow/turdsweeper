package cell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// Cell states for flagging
const (
	BlankState = iota
	FlagState
	MaybeState
)

// CellSize is the size of each cell in pixels
const CellSize = 40

// Colors for cell states
var (
	UnrevealedColor = color.RGBA{R: 180, G: 180, B: 180, A: 255}
	RevealedColor   = color.RGBA{R: 220, G: 220, B: 220, A: 255}
)

// Cell represents a single cell widget on the game board.
// It is a simple UI widget that displays icons and emits click events.
// All game logic is handled by the game package.
type Cell struct {
	widget.BaseWidget
	state      int
	revealed   bool
	background *canvas.Rectangle
	image      *canvas.Image

	// Callbacks - set by game package
	OnLeftClick  func()
	OnRightClick func(newState int)
}

// NewCell creates a new cell widget
func NewCell() *Cell {
	bg := canvas.NewRectangle(UnrevealedColor)
	img := canvas.NewImageFromResource(nil)
	img.FillMode = canvas.ImageFillContain
	img.Hide()

	c := &Cell{
		background: bg,
		image:      img,
		state:      BlankState,
	}
	c.ExtendBaseWidget(c)

	return c
}

// State returns the current flag state (BlankState, FlagState, or MaybeState)
func (c *Cell) State() int {
	return c.state
}

// IsRevealed returns whether the cell has been revealed
func (c *Cell) IsRevealed() bool {
	return c.revealed
}

// SetIcon sets the icon displayed on the cell
func (c *Cell) SetIcon(icon fyne.Resource) {
	c.setIconNoRefresh(icon)
	c.image.Refresh()
}

// setIconNoRefresh sets the icon without triggering a refresh
func (c *Cell) setIconNoRefresh(icon fyne.Resource) {
	c.image.Resource = icon
	if icon != nil {
		c.image.Show()
	} else {
		c.image.Hide()
	}
}

// SetRevealed marks the cell as revealed and updates its appearance
func (c *Cell) SetRevealed(revealed bool) {
	c.setRevealedNoRefresh(revealed)
	c.background.Refresh()
}

// setRevealedNoRefresh sets revealed state without triggering a refresh
func (c *Cell) setRevealedNoRefresh(revealed bool) {
	c.revealed = revealed
	if revealed {
		c.background.FillColor = RevealedColor
		c.state = BlankState // Clear any flag state when revealed
	} else {
		c.background.FillColor = UnrevealedColor
	}
}

// RevealWithIcon sets both revealed state and icon efficiently (single refresh)
func (c *Cell) RevealWithIcon(icon fyne.Resource) {
	c.RevealWithIconNoRefresh(icon)
	c.Refresh()
}

// RevealWithIconNoRefresh sets revealed state and icon without refreshing.
// Call Refresh() manually after batch updates.
func (c *Cell) RevealWithIconNoRefresh(icon fyne.Resource) {
	c.setRevealedNoRefresh(true)
	c.setIconNoRefresh(icon)
}

// Reset resets the cell to its initial state
func (c *Cell) Reset() {
	c.revealed = false
	c.state = BlankState
	c.background.FillColor = UnrevealedColor
	c.background.Refresh()
	c.image.Resource = nil
	c.image.Hide()
	c.image.Refresh()
}

// cycleState cycles through blank -> flag -> maybe -> blank
func (c *Cell) cycleState() {
	if c.revealed {
		return
	}
	oldState := c.state
	switch c.state {
	case BlankState:
		c.state = FlagState
	case FlagState:
		c.state = MaybeState
	case MaybeState:
		c.state = BlankState
	}

	// Notify callback if state actually changed
	if c.state != oldState && c.OnRightClick != nil {
		c.OnRightClick(c.state)
	}
}

// CreateRenderer returns the renderer for this cell widget
func (c *Cell) CreateRenderer() fyne.WidgetRenderer {
	return &cellRenderer{
		background: c.background,
		image:      c.image,
	}
}

// MinSize returns the minimum size of the cell
func (c *Cell) MinSize() fyne.Size {
	return fyne.NewSize(CellSize, CellSize)
}

type cellRenderer struct {
	background *canvas.Rectangle
	image      *canvas.Image
}

func (r *cellRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	r.background.Move(fyne.NewPos(0, 0))
	r.image.Resize(size)
	r.image.Move(fyne.NewPos(0, 0))
}

func (r *cellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(CellSize, CellSize)
}

func (r *cellRenderer) Refresh() {
	r.background.Refresh()
	r.image.Refresh()
}

func (r *cellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.image}
}

func (r *cellRenderer) Destroy() {}

// MouseDown handles mouse button press
func (c *Cell) MouseDown(e *desktop.MouseEvent) {
	switch e.Button {
	case desktop.MouseButtonPrimary:
		if c.OnLeftClick != nil {
			c.OnLeftClick()
		}
	case desktop.MouseButtonSecondary:
		c.cycleState()
	}
}

// MouseUp is required to implement desktop.Mouseable
func (c *Cell) MouseUp(e *desktop.MouseEvent) {}
