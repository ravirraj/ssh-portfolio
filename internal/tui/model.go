package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// Screen identifies the active top-level screen for a session.
// Kept explicit so an independent arcade screen can be routed in a later phase.
type Screen int

const (
	ScreenPortfolio Screen = iota
)

// Focus identifies which pane currently owns keyboard navigation.
type Focus int

const (
	FocusNav Focus = iota
	FocusContent
)

// SessionInfo holds per-connection terminal dimensions passed into a session's TUI model.
type SessionInfo struct {
	Width  int
	Height int
}

var sections = []ui.NavSection{
	{Number: "01", Label: "Overview"},
	{Number: "02", Label: "Projects"},
	{Number: "03", Label: "Open source"},
	{Number: "04", Label: "Stack"},
	{Number: "05", Label: "Resume"},
	{Number: "06", Label: "Links"},
}

// Model is the root Bubble Tea v2 model for a single SSH session.
type Model struct {
	portfolio       portfolio.Portfolio
	theme           ui.Theme
	isDarkBg        bool
	colorProfile    colorprofile.Profile
	screen          Screen
	focus           Focus
	activeSection   int
	selectedProject int
	projectExpanded bool
	scrollOffset    int
	width           int
	height          int
	quitting        bool
}

// NewModel creates an independent TUI model instance for an SSH session.
func NewModel(p portfolio.Portfolio, sess SessionInfo) Model {
	w := sess.Width
	if w <= 0 {
		w = 80
	}
	h := sess.Height
	if h <= 0 {
		h = 24
	}
	return Model{
		portfolio:    p,
		theme:        ui.DefaultTheme(),
		isDarkBg:     true,
		colorProfile: colorprofile.TrueColor,
		screen:       ScreenPortfolio,
		focus:        FocusNav,
		width:        w,
		height:       h,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		m.clampScroll()
		return m, nil

	case tea.ColorProfileMsg:
		m.colorProfile = msg.Profile
		m.theme = ui.NewTheme(m.isDarkBg, m.colorProfile)
		return m, nil

	case tea.BackgroundColorMsg:
		m.isDarkBg = msg.IsDark()
		m.theme = ui.NewTheme(m.isDarkBg, m.colorProfile)
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "tab", "shift+tab":
			if m.focus == FocusNav {
				m.focus = FocusContent
			} else {
				m.focus = FocusNav
			}
			return m, nil

		case "1", "2", "3", "4", "5", "6":
			idx := int(msg.String()[0] - '1')
			m.switchSection(idx)
			return m, nil

		case "up", "k":
			m.moveUp()
			return m, nil

		case "down", "j":
			m.moveDown()
			return m, nil

		case "enter":
			if m.focus == FocusNav {
				m.focus = FocusContent
				return m, nil
			}
			if m.activeSection == 1 && len(m.portfolio.Projects) > 0 {
				m.projectExpanded = !m.projectExpanded
				m.scrollOffset = 0
			}
			return m, nil

		case "esc":
			if m.activeSection == 1 && m.projectExpanded {
				m.projectExpanded = false
				m.scrollOffset = 0
				return m, nil
			}
			if m.focus == FocusContent {
				m.focus = FocusNav
			}
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) switchSection(idx int) {
	if idx < 0 || idx >= len(sections) {
		return
	}
	if m.activeSection != idx {
		m.activeSection = idx
		m.scrollOffset = 0
		m.projectExpanded = false
	}
}

func (m *Model) moveUp() {
	if m.focus == FocusNav {
		if m.activeSection > 0 {
			m.switchSection(m.activeSection - 1)
		}
		return
	}

	if m.activeSection == 1 && !m.projectExpanded {
		if m.selectedProject > 0 {
			m.selectedProject--
			m.scrollOffset = 0
		}
		return
	}

	if m.scrollOffset > 0 {
		m.scrollOffset--
	}
}

func (m *Model) moveDown() {
	if m.focus == FocusNav {
		if m.activeSection < len(sections)-1 {
			m.switchSection(m.activeSection + 1)
		}
		return
	}

	if m.activeSection == 1 && !m.projectExpanded {
		if m.selectedProject < len(m.portfolio.Projects)-1 {
			m.selectedProject++
			m.scrollOffset = 0
		}
		return
	}

	m.scrollOffset++
	m.clampScroll()
}

func (m *Model) clampScroll() {
	_, contentW, bodyH := m.layoutDimensions()
	lines := m.renderSectionContent(contentW)
	maxOffset := len(lines) - bodyH
	if maxOffset < 0 {
		maxOffset = 0
	}
	m.scrollOffset = ui.Clamp(m.scrollOffset, 0, maxOffset)
}

type layoutMode int

const (
	layoutTwoPane layoutMode = iota
	layoutCompact
	layoutMinimal
)

func (m Model) mode() layoutMode {
	if m.width >= 76 && m.height >= 18 {
		return layoutTwoPane
	}
	if m.width >= 48 && m.height >= 14 {
		return layoutCompact
	}
	return layoutMinimal
}

const maxWorkspaceWidth = 108

func (m Model) workspaceBounds() (padLeft, innerW int) {
	padX := 2
	if m.width < 48 {
		padX = 1
	}
	avail := ui.Clamp(m.width-2*padX, 16, m.width)
	innerW = ui.Clamp(avail, 16, maxWorkspaceWidth)
	padLeft = (m.width - innerW) / 2
	if padLeft < 0 {
		padLeft = 0
	}
	return padLeft, innerW
}

func (m Model) layoutDimensions() (navW, contentW, bodyH int) {
	_, innerW := m.workspaceBounds()

	switch m.mode() {
	case layoutTwoPane:
		navW = 22
		sepW := 6 // "  │   "
		contentW = ui.Clamp(innerW-navW-sepW, 20, innerW)
		// Header (2) + blank (1) + top rule (1) + blank (1) + body + blank (1) + bottom rule (1) + footer (1) = 8 chrome lines
		bodyH = ui.Clamp(m.height-8, 4, m.height)
		return navW, contentW, bodyH
	case layoutCompact:
		contentW = innerW
		// Header (1) + top rule (1) + compact nav (2) + rule (1) + body + bottom rule (1) + footer (1)
		navLines := strings.Count(ui.RenderCompactNav(m.theme, sections, m.activeSection, m.focus == FocusNav, innerW), "\n") + 1
		bodyH = ui.Clamp(m.height-(5+navLines), 3, m.height)
		return 0, contentW, bodyH
	default:
		contentW = innerW
		// Minimal header (1) + rule (1) + body + rule (1) + footer (1)
		bodyH = ui.Clamp(m.height-4, 2, m.height)
		return 0, contentW, bodyH
	}
}

func (m Model) footerHints() []ui.KeyHint {
	if m.mode() == layoutMinimal {
		return []ui.KeyHint{
			{Key: "1-6", Desc: "Sec"},
			{Key: "j/k", Desc: "Scroll"},
			{Key: "q", Desc: "Quit"},
		}
	}

	hints := []ui.KeyHint{
		{Key: "Tab", Desc: "Focus"},
		{Key: "j/k", Desc: "Navigate"},
	}

	switch {
	case m.focus == FocusNav:
		hints = append(hints, ui.KeyHint{Key: "Enter", Desc: "Open"})
	case m.activeSection == 1 && m.projectExpanded:
		hints = append(hints, ui.KeyHint{Key: "Esc", Desc: "Collapse"})
	case m.activeSection == 1:
		hints = append(hints, ui.KeyHint{Key: "Enter", Desc: "Expand"})
	default:
		hints = append(hints, ui.KeyHint{Key: "Esc", Desc: "Back"})
	}

	hints = append(hints, ui.KeyHint{Key: "q", Desc: "Quit"})
	return hints
}

// View implements tea.Model.
func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	padLeft, innerW := m.workspaceBounds()
	margin := strings.Repeat(" ", padLeft)
	navW, contentW, bodyH := m.layoutDimensions()

	allLines := m.renderSectionContent(contentW)
	visibleLines, clampedOffset := ui.RenderViewport(allLines, m.scrollOffset, bodyH, contentW)

	scrollInfo := ""
	if len(allLines) > bodyH {
		scrollInfo = fmt.Sprintf("%d/%d", clampedOffset+1, len(allLines)-bodyH+1)
	}

	var frame []string
	switch m.mode() {
	case layoutTwoPane:
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj.", "INTERACTIVE PORTFOLIO", "● Connected", false)
		for _, l := range strings.Split(hdr, "\n") {
			frame = append(frame, margin+l)
		}
		frame = append(frame, "")
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, "")

		navLines := ui.RenderNav(m.theme, sections, m.activeSection, m.focus == FocusNav, navW)
		pane := ui.JoinTwoPane(m.theme, navLines, visibleLines, navW, contentW, bodyH)
		for _, l := range strings.Split(pane, "\n") {
			frame = append(frame, margin+l)
		}

		frame = append(frame, "")
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+ui.RenderFooter(m.theme, m.footerHints(), innerW, scrollInfo))

	case layoutCompact:
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj.", "", "● Connected", true)
		frame = append(frame, margin+hdr)
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		cnav := ui.RenderCompactNav(m.theme, sections, m.activeSection, m.focus == FocusNav, innerW)
		for _, l := range strings.Split(cnav, "\n") {
			frame = append(frame, margin+l)
		}
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		for _, l := range visibleLines {
			frame = append(frame, margin+l)
		}

		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+ui.RenderFooter(m.theme, m.footerHints(), innerW, scrollInfo))

	default:
		sec := sections[m.activeSection]
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj. · "+sec.Number+"/"+fmt.Sprintf("%02d", len(sections)), "", "●", true)
		frame = append(frame, margin+hdr)
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		for _, l := range visibleLines {
			frame = append(frame, margin+l)
		}

		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+ui.RenderFooter(m.theme, m.footerHints(), innerW, scrollInfo))
	}

	v := tea.NewView(strings.Join(frame, "\n"))
	v.AltScreen = true
	v.WindowTitle = "ravirraj. — Interactive Portfolio"
	return v
}
