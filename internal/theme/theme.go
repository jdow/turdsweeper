package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// TurdSweeperTheme is a custom theme with better contrast for disabled elements
type TurdSweeperTheme struct{}

var _ fyne.Theme = (*TurdSweeperTheme)(nil)

func (t *TurdSweeperTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameDisabled {
		// More visible gray for disabled text (default is too faint)
		return color.RGBA{R: 120, G: 120, B: 120, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (t *TurdSweeperTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *TurdSweeperTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *TurdSweeperTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
