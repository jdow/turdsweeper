package mode_test

import (
	"os"
	"testing"

	"github.com/jdow/turdsweeper/internal/mode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

// mockWindow implements fyne.Window for testing
type mockWindow struct {
	fyne.Window
	resizeCalled bool
	lastSize     fyne.Size
}

func newMockWindow() *mockWindow {
	return &mockWindow{
		Window: test.NewWindow(nil),
	}
}

func (m *mockWindow) Resize(size fyne.Size) {
	m.resizeCalled = true
	m.lastSize = size
	m.Window.Resize(size)
}

func TestNewModeSelector(t *testing.T) {
	window := newMockWindow()
	called := false
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		called = true
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)

	if ms == nil {
		t.Fatal("NewModeSelector returned nil")
	}

	// Should start with Easy settings (9x9x10)
	w, h, tc := ms.Settings()
	if w != 9 || h != 9 || tc != 10 {
		t.Errorf("Initial settings = (%d, %d, %d), want (9, 9, 10)", w, h, tc)
	}

	// Callback should not have been called yet
	if called {
		t.Error("onStartGame was called during construction")
	}
	_ = lastWidth
	_ = lastHeight
	_ = lastTurdCount
}

func TestModeSelectorContainer(t *testing.T) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	container := ms.Container()
	if container == nil {
		t.Fatal("Container() returned nil")
	}

	// Container should be the same instance on multiple calls
	container2 := ms.Container()
	if container != container2 {
		t.Error("Container() returns different instances")
	}
}

func TestModeSelectorSettings(t *testing.T) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	w, h, tc := ms.Settings()

	// Should return Easy mode defaults
	if w != 9 {
		t.Errorf("Settings width = %d, want 9", w)
	}
	if h != 9 {
		t.Errorf("Settings height = %d, want 9", h)
	}
	if tc != 10 {
		t.Errorf("Settings turdCount = %d, want 10", tc)
	}
}

func TestModeSelectorStartInitialGame(t *testing.T) {
	window := newMockWindow()
	callCount := 0
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		callCount++
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	ms.StartInitialGame()

	if callCount != 1 {
		t.Errorf("onStartGame called %d times, want 1", callCount)
	}

	if lastWidth != 9 || lastHeight != 9 || lastTurdCount != 10 {
		t.Errorf("StartInitialGame settings = (%d, %d, %d), want (9, 9, 10)",
			lastWidth, lastHeight, lastTurdCount)
	}

	// Window should have been resized
	if !window.resizeCalled {
		t.Error("Window was not resized")
	}
}

func TestModeSelectorResizeWindow(t *testing.T) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	ms.ResizeWindow()

	if !window.resizeCalled {
		t.Error("ResizeWindow did not resize the window")
	}

	// For Easy mode (9x9), expected size is 9*40 = 360 width, 9*40 + 120 = 480 height
	expectedWidth := float32(9 * 40)
	expectedHeight := float32(9*40 + 120)

	if window.lastSize.Width != expectedWidth {
		t.Errorf("Window width = %f, want %f", window.lastSize.Width, expectedWidth)
	}
	if window.lastSize.Height != expectedHeight {
		t.Errorf("Window height = %f, want %f", window.lastSize.Height, expectedHeight)
	}
}

func TestModeSelectorContainerNotNil(t *testing.T) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	container := ms.Container()
	if container == nil {
		t.Fatal("Container should not be nil")
	}

	// Container should have a valid min size
	minSize := container.MinSize()
	if minSize.Width <= 0 || minSize.Height <= 0 {
		t.Errorf("Container has invalid min size: %v", minSize)
	}
}

func TestMultipleModeSelectorCreation(t *testing.T) {
	// Test that we can create multiple mode selectors
	for i := 0; i < 5; i++ {
		window := newMockWindow()
		ms := mode.NewModeSelector(window, func(w, h, tc int) {})

		if ms == nil {
			t.Fatalf("Failed to create ModeSelector %d", i)
		}

		container := ms.Container()
		if container == nil {
			t.Fatalf("ModeSelector %d has nil container", i)
		}
	}
}

func TestModeSelectorEasyButton(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	// Container is a VBox with modeBar as first child
	// modeBar is an HBox with [Easy, Medium, Hard, Custom] buttons
	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	mediumBtn := modeBar.Objects[1]
	easyBtn := modeBar.Objects[0]

	// First tap Medium to change away from Easy (Easy is default and disabled)
	test.Tap(mediumBtn.(fyne.Tappable))

	// Now tap Easy button - it should be enabled now
	test.Tap(easyBtn.(fyne.Tappable))

	if lastWidth != 9 || lastHeight != 9 || lastTurdCount != 10 {
		t.Errorf("Easy mode settings = (%d, %d, %d), want (9, 9, 10)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorMediumButton(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	mediumBtn := modeBar.Objects[1]

	test.Tap(mediumBtn.(fyne.Tappable))

	if lastWidth != 16 || lastHeight != 16 || lastTurdCount != 40 {
		t.Errorf("Medium mode settings = (%d, %d, %d), want (16, 16, 40)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorHardButton(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	hardBtn := modeBar.Objects[2]

	test.Tap(hardBtn.(fyne.Tappable))

	if lastWidth != 30 || lastHeight != 16 || lastTurdCount != 99 {
		t.Errorf("Hard mode settings = (%d, %d, %d), want (30, 16, 99)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorCustomButton(t *testing.T) {
	window := newMockWindow()
	callCount := 0

	onStartGame := func(w, h, tc int) {
		callCount++
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	customBtn := modeBar.Objects[3]

	// Custom button should NOT trigger onStartGame, just show input fields
	test.Tap(customBtn.(fyne.Tappable))

	if callCount != 0 {
		t.Errorf("Custom button triggered onStartGame %d times, want 0", callCount)
	}
}

func TestModeSelectorCustomStartButton(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	// First tap Custom to enable input fields
	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	customBtn := modeBar.Objects[3]
	test.Tap(customBtn.(fyne.Tappable))

	// Settings row is second child of container
	settingsRow := container.(*fyne.Container).Objects[1].(*fyne.Container)
	// Settings row: [Label, Entry, Label, Entry, Label, Entry, StartButton]
	startBtn := settingsRow.Objects[6]

	test.Tap(startBtn.(fyne.Tappable))

	// Default custom values are the current Easy settings (9, 9, 10)
	// but with validation applied
	if lastWidth < 5 || lastHeight < 5 || lastTurdCount < 1 {
		t.Errorf("Custom start settings invalid: (%d, %d, %d)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorCustomWithInvalidInput(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	// Tap Custom
	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	customBtn := modeBar.Objects[3]
	test.Tap(customBtn.(fyne.Tappable))

	// Get entries and set invalid values
	settingsRow := container.(*fyne.Container).Objects[1].(*fyne.Container)
	widthEntry := settingsRow.Objects[1].(*widget.Entry)
	heightEntry := settingsRow.Objects[3].(*widget.Entry)
	turdsEntry := settingsRow.Objects[5].(*widget.Entry)

	// Set values that are too small
	widthEntry.SetText("2")
	heightEntry.SetText("3")
	turdsEntry.SetText("0")

	startBtn := settingsRow.Objects[6]
	test.Tap(startBtn.(fyne.Tappable))

	// Should be clamped to minimums
	if lastWidth != 5 {
		t.Errorf("Width should be clamped to 5, got %d", lastWidth)
	}
	if lastHeight != 5 {
		t.Errorf("Height should be clamped to 5, got %d", lastHeight)
	}
	if lastTurdCount != 1 {
		t.Errorf("TurdCount should be clamped to 1, got %d", lastTurdCount)
	}
}

func TestModeSelectorCustomWithTooManyTurds(t *testing.T) {
	window := newMockWindow()
	var lastWidth, lastHeight, lastTurdCount int

	onStartGame := func(w, h, tc int) {
		lastWidth = w
		lastHeight = h
		lastTurdCount = tc
	}

	ms := mode.NewModeSelector(window, onStartGame)
	container := ms.Container()

	// Tap Custom
	modeBar := container.(*fyne.Container).Objects[0].(*fyne.Container)
	customBtn := modeBar.Objects[3]
	test.Tap(customBtn.(fyne.Tappable))

	// Get entries and set turds > cells
	settingsRow := container.(*fyne.Container).Objects[1].(*fyne.Container)
	widthEntry := settingsRow.Objects[1].(*widget.Entry)
	heightEntry := settingsRow.Objects[3].(*widget.Entry)
	turdsEntry := settingsRow.Objects[5].(*widget.Entry)

	widthEntry.SetText("5")
	heightEntry.SetText("5")
	turdsEntry.SetText("100") // 100 > 5*5 = 25

	startBtn := settingsRow.Objects[6]
	test.Tap(startBtn.(fyne.Tappable))

	// Should be clamped to width*height - 1 = 24
	if lastTurdCount != 24 {
		t.Errorf("TurdCount should be clamped to 24, got %d", lastTurdCount)
	}
	_ = lastWidth
	_ = lastHeight
}

func BenchmarkNewModeSelector(b *testing.B) {
	window := newMockWindow()
	onStartGame := func(w, h, tc int) {}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mode.NewModeSelector(window, onStartGame)
	}
}

func BenchmarkModeSelectorSettings(b *testing.B) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ms.Settings()
	}
}

func BenchmarkModeSelectorContainer(b *testing.B) {
	window := newMockWindow()
	ms := mode.NewModeSelector(window, func(w, h, tc int) {})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ms.Container()
	}
}
