package main

import (
	"fmt"

	"github.com/jdow/turdsweeper/internal/game"
	apptheme "github.com/jdow/turdsweeper/internal/theme"

	"fyne.io/fyne/v2/app"
)

func main() {
	myApp := app.New()
	myApp.Settings().SetTheme(&apptheme.TurdSweeperTheme{})
	w := myApp.NewWindow("TurdSweeper")

	g := game.NewGame(w)
	g.StartInitialGame()

	w.Show()
	myApp.Run()
	tidyUp()
}

func tidyUp() {
	fmt.Println("Exited")
}
