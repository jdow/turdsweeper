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

// mockWindow implements fyne.Window for testing.
type mockWindow struct {
	fyne.Window
	resizeCalled bool
	lastSize     fyne.Size
}

func newMockWindow() *mockWindow {
	return &mockWindow{Window: test.NewWindow(nil)}
}

func (m *mockWindow) Resize(size fyne.Size) {
	m.resizeCalled = true
	m.lastSize = size
	m.Window.Resize(size)
}

func modeBar(t *testing.T, ms *mode.ModeSelector) *fyne.Container {
	t.Helper()
	return ms.Container().(*fyne.Container).Objects[0].(*fyne.Container)
}

func settingsRow(t *testing.T, ms *mode.ModeSelector) *fyne.Container {
	t.Helper()
	return ms.Container().(*fyne.Container).Objects[1].(*fyne.Container)
}

func customEntries(t *testing.T, ms *mode.ModeSelector) (*widget.Entry, *widget.Entry, *widget.Entry) {
	t.Helper()
	row := settingsRow(t, ms)
	return row.Objects[1].(*widget.Entry), row.Objects[3].(*widget.Entry), row.Objects[5].(*widget.Entry)
}

func tapCustom(t *testing.T, ms *mode.ModeSelector) {
	t.Helper()
	test.Tap(modeBar(t, ms).Objects[3].(fyne.Tappable))
}

func tapStart(t *testing.T, ms *mode.ModeSelector) {
	t.Helper()
	test.Tap(settingsRow(t, ms).Objects[6].(fyne.Tappable))
}

func validationMessage(t *testing.T, ms *mode.ModeSelector) string {
	t.Helper()
	return settingsRow(t, ms).Objects[7].(*widget.Label).Text
}

func TestNewModeSelector(t *testing.T) {
	window := newMockWindow()
	called := false

	ms := mode.NewModeSelector(window, func(int, int, int) { called = true })

	if ms == nil {
		t.Fatal("NewModeSelector returned nil")
	}

	w, h, tc := ms.Settings()
	if w != 9 || h != 9 || tc != 10 {
		t.Errorf("Initial settings = (%d, %d, %d), want (9, 9, 10)", w, h, tc)
	}
	if called {
		t.Error("onStartGame was called during construction")
	}
}

func TestModeSelectorContainer(t *testing.T) {
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})

	container := ms.Container()
	if container == nil {
		t.Fatal("Container() returned nil")
	}
	if container != ms.Container() {
		t.Error("Container() returns different instances")
	}
}

func TestModeSelectorSettings(t *testing.T) {
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})

	w, h, tc := ms.Settings()
	if w != 9 || h != 9 || tc != 10 {
		t.Errorf("Settings = (%d, %d, %d), want (9, 9, 10)", w, h, tc)
	}
}

func TestModeSelectorStartInitialGame(t *testing.T) {
	window := newMockWindow()
	callCount := 0
	var lastWidth, lastHeight, lastTurdCount int

	ms := mode.NewModeSelector(window, func(w, h, tc int) {
		callCount++
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})
	ms.StartInitialGame()

	if callCount != 1 {
		t.Errorf("onStartGame called %d times, want 1", callCount)
	}
	if lastWidth != 9 || lastHeight != 9 || lastTurdCount != 10 {
		t.Errorf("StartInitialGame settings = (%d, %d, %d), want (9, 9, 10)",
			lastWidth, lastHeight, lastTurdCount)
	}
	if !window.resizeCalled {
		t.Error("Window was not resized")
	}
	expectedWidth := float32(9 * 40)
	expectedHeight := float32(9*40 + 120)
	if window.lastSize.Width != expectedWidth || window.lastSize.Height != expectedHeight {
		t.Errorf("Window size = %v, want %vx%v", window.lastSize, expectedWidth, expectedHeight)
	}
}

func TestModeSelectorContainerNotNil(t *testing.T) {
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})

	minSize := ms.Container().MinSize()
	if minSize.Width <= 0 || minSize.Height <= 0 {
		t.Errorf("Container has invalid min size: %v", minSize)
	}
}

func TestMultipleModeSelectorCreation(t *testing.T) {
	for i := 0; i < 5; i++ {
		ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})
		if ms == nil || ms.Container() == nil {
			t.Fatalf("Failed to create ModeSelector %d", i)
		}
	}
}

func TestModeSelectorEasyButton(t *testing.T) {
	var lastWidth, lastHeight, lastTurdCount int
	ms := mode.NewModeSelector(newMockWindow(), func(w, h, tc int) {
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})

	// Easy is disabled initially, so switch away and back.
	test.Tap(modeBar(t, ms).Objects[1].(fyne.Tappable))
	test.Tap(modeBar(t, ms).Objects[0].(fyne.Tappable))

	if lastWidth != 9 || lastHeight != 9 || lastTurdCount != 10 {
		t.Errorf("Easy mode settings = (%d, %d, %d), want (9, 9, 10)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorMediumButton(t *testing.T) {
	var lastWidth, lastHeight, lastTurdCount int
	ms := mode.NewModeSelector(newMockWindow(), func(w, h, tc int) {
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})

	test.Tap(modeBar(t, ms).Objects[1].(fyne.Tappable))

	if lastWidth != 16 || lastHeight != 16 || lastTurdCount != 40 {
		t.Errorf("Medium mode settings = (%d, %d, %d), want (16, 16, 40)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorHardButton(t *testing.T) {
	var lastWidth, lastHeight, lastTurdCount int
	ms := mode.NewModeSelector(newMockWindow(), func(w, h, tc int) {
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})

	test.Tap(modeBar(t, ms).Objects[2].(fyne.Tappable))

	if lastWidth != 30 || lastHeight != 16 || lastTurdCount != 99 {
		t.Errorf("Hard mode settings = (%d, %d, %d), want (30, 16, 99)",
			lastWidth, lastHeight, lastTurdCount)
	}
}

func TestModeSelectorCustomButtonDoesNotStartGame(t *testing.T) {
	callCount := 0
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) { callCount++ })

	tapCustom(t, ms)

	if callCount != 0 {
		t.Errorf("Custom button triggered onStartGame %d times, want 0", callCount)
	}
}

func TestModeSelectorCustomStartButton(t *testing.T) {
	var lastWidth, lastHeight, lastTurdCount int
	ms := mode.NewModeSelector(newMockWindow(), func(w, h, tc int) {
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})

	tapCustom(t, ms)
	tapStart(t, ms)

	if lastWidth != 9 || lastHeight != 9 || lastTurdCount != 10 {
		t.Errorf("Custom start settings = (%d, %d, %d), want (9, 9, 10)",
			lastWidth, lastHeight, lastTurdCount)
	}
	if got := validationMessage(t, ms); got != "" {
		t.Errorf("Validation message = %q, want empty", got)
	}
}

func TestModeSelectorRejectsInvalidCustomInput(t *testing.T) {
	tests := []struct {
		name    string
		width   string
		height  string
		turds   string
		message string
	}{
		{"non-numeric width", "abc", "9", "10", "Width must be a whole number"},
		{"non-numeric height", "9", "x", "10", "Height must be a whole number"},
		{"non-numeric turds", "9", "9", "?", "Turds must be a whole number"},
		{"width too small", "2", "9", "10", "Width must be 5-100"},
		{"width too large", "1000", "9", "10", "Width must be 5-100"},
		{"height too small", "9", "2", "10", "Height must be 5-100"},
		{"height too large", "9", "1000", "10", "Height must be 5-100"},
		{"no turds", "9", "9", "0", "Turds must be 1-80"},
		{"too many turds", "5", "5", "100", "Turds must be 1-24"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callCount := 0
			ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) { callCount++ })

			tapCustom(t, ms)
			widthEntry, heightEntry, turdsEntry := customEntries(t, ms)
			widthEntry.SetText(tt.width)
			heightEntry.SetText(tt.height)
			turdsEntry.SetText(tt.turds)
			tapStart(t, ms)

			if callCount != 0 {
				t.Errorf("onStartGame called %d times for invalid input, want 0", callCount)
			}
			if got := validationMessage(t, ms); got != tt.message {
				t.Errorf("Validation message = %q, want %q", got, tt.message)
			}
		})
	}
}

func TestModeSelectorAcceptsMaximumTurds(t *testing.T) {
	var lastWidth, lastHeight, lastTurdCount int
	ms := mode.NewModeSelector(newMockWindow(), func(w, h, tc int) {
		lastWidth, lastHeight, lastTurdCount = w, h, tc
	})

	tapCustom(t, ms)
	widthEntry, heightEntry, turdsEntry := customEntries(t, ms)
	widthEntry.SetText("5")
	heightEntry.SetText("5")
	turdsEntry.SetText("24")
	tapStart(t, ms)

	if lastWidth != 5 || lastHeight != 5 || lastTurdCount != 24 {
		t.Errorf("Settings = (%d, %d, %d), want (5, 5, 24)",
			lastWidth, lastHeight, lastTurdCount)
	}
	if got := validationMessage(t, ms); got != "" {
		t.Errorf("Validation message = %q, want empty", got)
	}
}

func BenchmarkNewModeSelector(b *testing.B) {
	window := newMockWindow()
	onStartGame := func(int, int, int) {}

	b.ResetTimer()
	for range b.N {
		mode.NewModeSelector(window, onStartGame)
	}
}

func BenchmarkModeSelectorSettings(b *testing.B) {
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})
	b.ResetTimer()
	for range b.N {
		ms.Settings()
	}
}

func BenchmarkModeSelectorContainer(b *testing.B) {
	ms := mode.NewModeSelector(newMockWindow(), func(int, int, int) {})
	b.ResetTimer()
	for range b.N {
		ms.Container()
	}
}
