package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme defines shared color tokens for the terminal UI.
// Phase 2 will expand this into the full two-pane layout styling.
type Theme struct {
	Accent color.Color
	Muted  color.Color
	Border color.Color
}

// DefaultTheme returns the base color tokens.
func DefaultTheme() Theme {
	return Theme{
		Accent: lipgloss.Color("#7C9CFF"),
		Muted:  lipgloss.Color("#8B949E"),
		Border: lipgloss.Color("#30363D"),
	}
}
