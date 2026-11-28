package mode

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	cellSize = 40

	minWidth  = 5
	maxWidth  = 100
	minHeight = 5
	maxHeight = 100
	minTurds  = 1
)

// ModeSelector manages the game mode selection UI and settings.
type ModeSelector struct {
	width     int
	height    int
	turdCount int

	container   *fyne.Container
	modeBar     *fyne.Container
	settingsRow *fyne.Container

	easyBtn, mediumBtn, hardBtn, customBtn *widget.Button
	widthEntry, heightEntry, turdsEntry    *widget.Entry
	startBtn                               *widget.Button
	errorLabel                             *widget.Label

	window      fyne.Window
	onStartGame func(width, height, turdCount int)
}

// NewModeSelector creates a mode selector with the default (easy) settings.
func NewModeSelector(window fyne.Window, onStartGame func(width, height, turdCount int)) *ModeSelector {
	m := &ModeSelector{
		window:      window,
		onStartGame: onStartGame,
	}

	// Settings input fields.
	m.widthEntry = widget.NewEntry()
	m.heightEntry = widget.NewEntry()
	m.turdsEntry = widget.NewEntry()
	m.startBtn = widget.NewButton("Start", func() {
		m.startCustomGame()
	})
	m.errorLabel = widget.NewLabel("")

	m.settingsRow = container.NewHBox(
		widget.NewLabel("Width:"), m.widthEntry,
		widget.NewLabel("Height:"), m.heightEntry,
		widget.NewLabel("Turds:"), m.turdsEntry,
		m.startBtn,
		m.errorLabel,
	)

	m.easyBtn = widget.NewButton("Easy", func() {
		m.selectMode("easy", 9, 9, 10)
	})

	m.mediumBtn = widget.NewButton("Medium", func() {
		m.selectMode("medium", 16, 16, 40)
	})

	m.hardBtn = widget.NewButton("Hard", func() {
		m.selectMode("hard", 30, 16, 99)
	})

	m.customBtn = widget.NewButton("Custom", func() {
		m.clearError()
		m.updateButtons("custom")
		m.updateSettings(m.width, m.height, m.turdCount, true)
	})

	m.modeBar = container.NewHBox(m.easyBtn, m.mediumBtn, m.hardBtn, m.customBtn)
	m.container = container.NewVBox(m.modeBar, m.settingsRow)

	// Start with Easy.
	m.width, m.height, m.turdCount = 9, 9, 10
	m.updateButtons("easy")
	m.updateSettings(m.width, m.height, m.turdCount, false)

	return m
}

func (m *ModeSelector) selectMode(mode string, width, height, turdCount int) {
	m.clearError()
	m.width, m.height, m.turdCount = width, height, turdCount
	m.updateButtons(mode)
	m.updateSettings(width, height, turdCount, false)
	m.onStartGame(m.width, m.height, m.turdCount)
	m.resizeWindow()
}

// StartInitialGame starts the game with the current settings.
func (m *ModeSelector) StartInitialGame() {
	m.onStartGame(m.width, m.height, m.turdCount)
	m.resizeWindow()
}

func (m *ModeSelector) startCustomGame() {
	w, err := strconv.Atoi(m.widthEntry.Text)
	if err != nil {
		m.showError("Width must be a whole number")
		return
	}
	h, err := strconv.Atoi(m.heightEntry.Text)
	if err != nil {
		m.showError("Height must be a whole number")
		return
	}
	t, err := strconv.Atoi(m.turdsEntry.Text)
	if err != nil {
		m.showError("Turds must be a whole number")
		return
	}

	switch {
	case w < minWidth || w > maxWidth:
		m.showError(fmt.Sprintf("Width must be %d-%d", minWidth, maxWidth))
		return
	case h < minHeight || h > maxHeight:
		m.showError(fmt.Sprintf("Height must be %d-%d", minHeight, maxHeight))
		return
	case t < minTurds || t >= w*h:
		m.showError(fmt.Sprintf("Turds must be %d-%d", minTurds, w*h-1))
		return
	}

	m.clearError()
	m.width, m.height, m.turdCount = w, h, t
	m.updateSettings(m.width, m.height, m.turdCount, true)
	m.onStartGame(m.width, m.height, m.turdCount)
	m.resizeWindow()
}

func (m *ModeSelector) showError(message string) {
	m.errorLabel.SetText(message)
}

func (m *ModeSelector) clearError() {
	m.errorLabel.SetText("")
}

func (m *ModeSelector) updateSettings(w, h, t int, editable bool) {
	m.widthEntry.SetText(strconv.Itoa(w))
	m.heightEntry.SetText(strconv.Itoa(h))
	m.turdsEntry.SetText(strconv.Itoa(t))
	if editable {
		m.widthEntry.Enable()
		m.heightEntry.Enable()
		m.turdsEntry.Enable()
		m.startBtn.Show()
	} else {
		m.widthEntry.Disable()
		m.heightEntry.Disable()
		m.turdsEntry.Disable()
		m.startBtn.Hide()
	}
}

func (m *ModeSelector) updateButtons(active string) {
	m.easyBtn.Enable()
	m.mediumBtn.Enable()
	m.hardBtn.Enable()
	m.customBtn.Enable()
	switch active {
	case "easy":
		m.easyBtn.Disable()
	case "medium":
		m.mediumBtn.Disable()
	case "hard":
		m.hardBtn.Disable()
	case "custom":
		m.customBtn.Disable()
	}
}

func (m *ModeSelector) resizeWindow() {
	gridWidth := float32(m.width * cellSize)
	gridHeight := float32(m.height * cellSize)
	uiHeight := float32(120)
	m.window.Resize(fyne.NewSize(gridWidth, gridHeight+uiHeight))
}

// Container returns the mode selector UI.
func (m *ModeSelector) Container() fyne.CanvasObject {
	return m.container
}

// Settings returns the current width, height, and turd count.
func (m *ModeSelector) Settings() (width, height, turdCount int) {
	return m.width, m.height, m.turdCount
}
