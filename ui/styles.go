package ui

import "github.com/gdamore/tcell/v2"

// ApplyRetroTheme applies the retro green color scheme to tview
func ApplyRetroTheme() {
	// No need to import tview here, we'll apply it in app.go
}

// Theme colors
const (
	ColorBackground = tcell.ColorBlack
	ColorPrimary    = tcell.ColorLime
	ColorSecondary  = tcell.ColorGreen
	ColorTertiary   = tcell.ColorDarkGreen
	ColorError      = tcell.ColorRed
	ColorBorder     = tcell.ColorGreen
	ColorTitle      = tcell.ColorLime
)
