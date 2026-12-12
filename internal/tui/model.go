package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// Screen identifies the active top-level screen for a session.
// Kept explicit so an independent arcade screen can be routed in a later phase.
type Screen int

const (
	ScreenPortfolio Screen = iota
)

// SessionInfo holds per-connection metadata passed into a session's TUI model.
type SessionInfo struct {
	SessionID  string
	RemoteAddr string
	Width      int
	Height     int
}

// Model is the root Bubble Tea v2 model for a single SSH session.
type Model struct {
	portfolio portfolio.Portfolio
	session   SessionInfo
	theme     ui.Theme
	screen    Screen
	width     int
	height    int
	quitting  bool
}

// NewModel creates an independent TUI model instance for an SSH session.
func NewModel(p portfolio.Portfolio, sess SessionInfo) Model {
	return Model{
		portfolio: p,
		session:   sess,
		theme:     ui.DefaultTheme(),
		screen:    ScreenPortfolio,
		width:     sess.Width,
		height:    sess.Height,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model.
// Phase 1 renders a minimal transport verification view only.
func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s\n", m.portfolio.Overview.Name, m.portfolio.Overview.Role)
	fmt.Fprintf(&b, "Sections: %d | Loaded items: %d\n", m.portfolio.SectionCount(), m.portfolio.ContentCount())
	fmt.Fprintf(&b, "Connection: connected (session=%s, remote=%s, terminal=%dx%d)\n",
		m.session.SessionID, m.session.RemoteAddr, m.width, m.height)
	b.WriteString("\nPress Ctrl+C or q to disconnect.\n")

	v := tea.NewView(b.String())
	v.AltScreen = true
	v.WindowTitle = m.portfolio.Overview.Name + " — SSH Portfolio"
	return v
}
