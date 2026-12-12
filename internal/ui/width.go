package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// DisplayWidth returns the terminal cell width of s, ignoring ANSI escape sequences
// and accounting for wide Unicode graphemes.
func DisplayWidth(s string) int {
	return lipgloss.Width(s)
}

// Truncate truncates s to at most maxWidth terminal cells, preserving ANSI codes.
func Truncate(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if DisplayWidth(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	return ansi.Truncate(s, maxWidth, "…")
}

// Wrap wraps text to maxWidth terminal cells on word boundaries, preserving ANSI codes.
func Wrap(s string, maxWidth int) []string {
	if maxWidth <= 0 {
		return nil
	}
	if s == "" {
		return []string{""}
	}
	wrapped := ansi.Wordwrap(s, maxWidth, "")
	lines := strings.Split(wrapped, "\n")
	for i, line := range lines {
		if DisplayWidth(line) > maxWidth {
			lines[i] = Truncate(line, maxWidth)
		}
	}
	return lines
}

// PadRight pads s with trailing spaces so its terminal display width reaches width.
// If s is wider than width, it is truncated safely.
func PadRight(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := DisplayWidth(s)
	if w > width {
		s = Truncate(s, width)
		w = DisplayWidth(s)
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// Clamp restricts v to the inclusive range [minVal, maxVal].
func Clamp(v, minVal, maxVal int) int {
	if maxVal < minVal {
		return minVal
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
