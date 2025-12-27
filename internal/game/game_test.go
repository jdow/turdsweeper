package game_test

import (
	"testing"

	"github.com/jdow/turdsweeper/internal/game"

	"fyne.io/fyne/v2/test"
)

func TestNewGame(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("Test")

	g := game.NewGame(w)
	if g == nil {
		t.Fatal("NewGame returned nil")
	}
}

func TestGameStartInitialGame(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("Test")

	g := game.NewGame(w)
	g.StartInitialGame()

	// After starting, the container should be set
	container := g.Container()
	if container == nil {
		t.Fatal("Container is nil after StartInitialGame")
	}
}

func TestGameContainer(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("Test")

	g := game.NewGame(w)

	// Before starting, container may be nil
	// After starting, it should be set
	g.StartInitialGame()

	container := g.Container()
	if container == nil {
		t.Fatal("Container should not be nil after StartInitialGame")
	}
}
