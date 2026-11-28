package resources

import (
	"embed"
	"fmt"

	"fyne.io/fyne/v2"
)

//go:embed images/*
var f embed.FS

var FlagIcon = fyne.NewStaticResource("flag", readFile("images/happy.png"))
var MaybeIcon = fyne.NewStaticResource("maybe", readFile("images/maybe.png"))
var SadIcon = fyne.NewStaticResource("sad", readFile("images/sad.png"))
var CheckIcon = fyne.NewStaticResource("check", readFile("images/check.png"))
var FailIcon = fyne.NewStaticResource("fail", readFile("images/fail.png"))
var OneIcon = fyne.NewStaticResource("one", readFile("images/one.png"))
var TwoIcon = fyne.NewStaticResource("two", readFile("images/two.png"))
var ThreeIcon = fyne.NewStaticResource("three", readFile("images/three.png"))
var FourIcon = fyne.NewStaticResource("four", readFile("images/four.png"))
var FiveIcon = fyne.NewStaticResource("five", readFile("images/five.png"))
var SixIcon = fyne.NewStaticResource("six", readFile("images/six.png"))
var SevenIcon = fyne.NewStaticResource("seven", readFile("images/seven.png"))
var EightIcon = fyne.NewStaticResource("eight", readFile("images/eight.png"))

func readFile(path string) []byte {
	data, err := f.ReadFile(path)
	if err != nil {
		// An embedded file that cannot be read is a programming error, not a
		// runtime condition the user can recover from.
		panic(fmt.Sprintf("resources: read %s: %v", path, err))
	}
	return data
}
