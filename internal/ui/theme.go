package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Palette holds adaptive colors for dark and light terminal backgrounds.
type Palette struct {
	Primary       color.Color
	Secondary     color.Color
	Muted         color.Color
	SelectedBg    color.Color
	SelectedFg    color.Color
	SubtleSurface color.Color
	Separator     color.Color
	Accent        color.Color
}

// Theme centralizes all Lip Gloss v2 styles for the portfolio UI.
type Theme struct {
	IsDark     bool
	Monochrome bool
	Palette    Palette

	HeaderBrand   lipgloss.Style
	HeaderSub     lipgloss.Style
	HeaderStatus  lipgloss.Style
	NavHeading    lipgloss.Style
	NavItem       lipgloss.Style
	NavNum        lipgloss.Style
	NavSelected   lipgloss.Style
	NavFocused    lipgloss.Style
	CompactNav    lipgloss.Style
	CompactActive lipgloss.Style

	Eyebrow       lipgloss.Style
	HeroTitle     lipgloss.Style
	AccentLabel   lipgloss.Style
	SectionTitle  lipgloss.Style
	Body          lipgloss.Style
	SecondaryText lipgloss.Style
	MutedText     lipgloss.Style

	RowTitle    lipgloss.Style
	RowSelected lipgloss.Style
	RowFocused  lipgloss.Style

	MetricValue lipgloss.Style
	MetricLabel lipgloss.Style
	TechLabel   lipgloss.Style
	Separator   lipgloss.Style

	FooterKey  lipgloss.Style
	FooterDesc lipgloss.Style
}

// NewTheme constructs a Theme adapted for background polarity and color profile.
func NewTheme(isDark bool, profile colorprofile.Profile) Theme {
	ld := lipgloss.LightDark(isDark)
	mono := profile <= colorprofile.ASCII

	p := Palette{
		Primary:       ld(lipgloss.Color("#161616"), lipgloss.Color("#E1DFD5")),
		Secondary:     ld(lipgloss.Color("#52524E"), lipgloss.Color("#999999")),
		Muted:         ld(lipgloss.Color("#6E6E68"), lipgloss.Color("#777777")),
		SelectedBg:    ld(lipgloss.Color("#161616"), lipgloss.Color("#E1DFD5")),
		SelectedFg:    ld(lipgloss.Color("#F5F4EE"), lipgloss.Color("#161616")),
		SubtleSurface: ld(lipgloss.Color("#E6E4DC"), lipgloss.Color("#1C1C1B")),
		Separator:     ld(lipgloss.Color("#D2D0C7"), lipgloss.Color("#303030")),
		Accent:        ld(lipgloss.Color("#4B6B40"), lipgloss.Color("#A6B99A")),
	}

	navFocused := lipgloss.NewStyle().
		Foreground(p.SelectedFg).
		Background(p.SelectedBg).
		Bold(true)
	navSelected := lipgloss.NewStyle().
		Foreground(p.Primary).
		Background(p.SubtleSurface).
		Bold(true)
	rowFocused := lipgloss.NewStyle().
		Foreground(p.SelectedFg).
		Background(p.SelectedBg).
		Bold(true)
	rowSelected := lipgloss.NewStyle().
		Foreground(p.Primary).
		Background(p.SubtleSurface).
		Bold(true)
	compactActive := lipgloss.NewStyle().
		Foreground(p.SelectedFg).
		Background(p.SelectedBg).
		Bold(true)

	if mono {
		navFocused = lipgloss.NewStyle().Reverse(true).Bold(true)
		navSelected = lipgloss.NewStyle().Bold(true)
		rowFocused = lipgloss.NewStyle().Reverse(true).Bold(true)
		rowSelected = lipgloss.NewStyle().Bold(true)
		compactActive = lipgloss.NewStyle().Reverse(true).Bold(true)
	}

	return Theme{
		IsDark:     isDark,
		Monochrome: mono,
		Palette:    p,

		HeaderBrand:   lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		HeaderSub:     lipgloss.NewStyle().Foreground(p.Muted),
		HeaderStatus:  lipgloss.NewStyle().Foreground(p.Accent),
		NavHeading:    lipgloss.NewStyle().Foreground(p.Muted).Bold(true),
		NavItem:       lipgloss.NewStyle().Foreground(p.Secondary),
		NavNum:        lipgloss.NewStyle().Foreground(p.Muted),
		NavSelected:   navSelected,
		NavFocused:    navFocused,
		CompactNav:    lipgloss.NewStyle().Foreground(p.Secondary),
		CompactActive: compactActive,

		Eyebrow:       lipgloss.NewStyle().Foreground(p.Muted).Bold(true),
		HeroTitle:     lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		AccentLabel:   lipgloss.NewStyle().Foreground(p.Accent).Bold(true),
		SectionTitle:  lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		Body:          lipgloss.NewStyle().Foreground(p.Primary),
		SecondaryText: lipgloss.NewStyle().Foreground(p.Secondary),
		MutedText:     lipgloss.NewStyle().Foreground(p.Muted),

		RowTitle:    lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		RowSelected: rowSelected,
		RowFocused:  rowFocused,

		MetricValue: lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		MetricLabel: lipgloss.NewStyle().Foreground(p.Muted),
		TechLabel:   lipgloss.NewStyle().Foreground(p.Secondary).Background(p.SubtleSurface).Padding(0, 1),
		Separator:   lipgloss.NewStyle().Foreground(p.Separator),

		FooterKey:  lipgloss.NewStyle().Foreground(p.Primary).Bold(true),
		FooterDesc: lipgloss.NewStyle().Foreground(p.Muted),
	}
}

// DefaultTheme returns the dark-background TrueColor reference theme.
func DefaultTheme() Theme {
	return NewTheme(true, colorprofile.TrueColor)
}
