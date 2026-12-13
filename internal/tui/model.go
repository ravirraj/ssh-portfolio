package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
	"github.com/ravirraj/tui-portfolio/internal/assistant"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// Screen identifies the active top-level screen for a session.
type Screen int

const (
	ScreenPortfolio Screen = iota
	ScreenArcade
)

// Focus identifies which pane currently owns keyboard navigation.
type Focus int

const (
	FocusNav Focus = iota
	FocusContent
)

// InteractionMode identifies the active input/overlay mode.
type InteractionMode int

const (
	ModeNormal InteractionMode = iota
	ModeSearch
	ModeCommand
	ModeHelp
)

// SessionInfo holds per-connection terminal dimensions and optional wiring.
type SessionInfo struct {
	Width              int
	Height             int
	AssistantClient    *assistant.Client
	AssistantSessionID string
	SessionCtx         context.Context
	ArcadeGuard        *arcade.SessionGuard
	ArcadeSeed         int64
}

// Model is the root Bubble Tea v2 model for a single SSH session.
type Model struct {
	portfolio         portfolio.Portfolio
	searchIndex       SearchIndex
	commands          CommandRegistry
	theme             ui.Theme
	isDarkBg          bool
	colorProfile      colorprofile.Profile
	screen            Screen
	modeState         InteractionMode
	cmdLine           cmdLine
	assistant         assistantState
	arcade            arcade.Model
	arcadeGuard       *arcade.SessionGuard
	arcadeSeed        int64
	arcadeInitialized bool
	helpScroll        int
	focus             Focus
	activeSection     SectionID
	scrollOffsets     [sectionCount]int
	overviewShortcut  int
	projects          expandableList
	prs               expandableList
	selectedLink      int
	width             int
	height            int
	quitting          bool
}

const (
	minTermWidth  = 1
	maxTermWidth  = 400
	minTermHeight = 1
	maxTermHeight = 120
)

// NewModel creates an independent TUI model instance for an SSH session.
func NewModel(p portfolio.Portfolio, sess SessionInfo) Model {
	return NewModelWithIndex(p, NewSearchIndex(p), sess)
}

// NewModelWithIndex creates an independent TUI model sharing a prebuilt immutable SearchIndex.
func NewModelWithIndex(p portfolio.Portfolio, idx SearchIndex, sess SessionInfo) Model {
	w := sess.Width
	if w <= 0 {
		w = 80
	} else if w > maxTermWidth {
		w = maxTermWidth
	}
	h := sess.Height
	if h <= 0 {
		h = 24
	} else if h > maxTermHeight {
		h = maxTermHeight
	}
	seed := sess.ArcadeSeed
	if seed == 0 {
		seed = 1
	}
	return Model{
		portfolio:     p,
		searchIndex:   idx,
		commands:      NewCommandRegistry(),
		theme:         ui.DefaultTheme(),
		isDarkBg:      true,
		colorProfile:  colorprofile.TrueColor,
		screen:        ScreenPortfolio,
		modeState:     ModeNormal,
		focus:         FocusNav,
		activeSection: SectionOverview,
		width:         w,
		height:        h,
		arcadeGuard:   sess.ArcadeGuard,
		arcadeSeed:    seed,
		assistant: assistantState{
			client:     sess.AssistantClient,
			sessionID:  sess.AssistantSessionID,
			sessionCtx: sess.SessionCtx,
			input:      cmdLine{maxRunes: assistant.MaxMessageChars},
		},
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

func (m *Model) isAtBottom(sec SectionID) bool {
	_, contentW, bodyH := m.layoutDimensions()
	lines := m.renderSectionContent(contentW)
	maxOffset := max(0, len(lines)-bodyH)
	return m.scrollOffsets[sec] >= maxOffset
}

func (m *Model) scrollToBottom(sec SectionID) {
	_, contentW, bodyH := m.layoutDimensions()
	lines := m.renderSectionContent(contentW)
	m.scrollOffsets[sec] = max(0, len(lines)-bodyH)
}

// View implements tea.Model.
func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	if m.screen == ScreenArcade {
		v := tea.NewView(m.arcade.View(m.theme))
		v.AltScreen = true
		v.WindowTitle = "ASTEROID FIELD — ravirraj."
		return v
	}

	padLeft, innerW := m.workspaceBounds()
	margin := strings.Repeat(" ", padLeft)
	navW, contentW, bodyH := m.layoutDimensions()

	var allLines []string
	if m.modeState == ModeHelp {
		allLines = m.renderHelp(contentW)
	} else {
		allLines = m.renderSectionContent(contentW)
	}
	currentScroll := *m.activeScrollPtr()
	visibleLines, clampedOffset := ui.RenderViewport(allLines, currentScroll, bodyH, contentW)

	scrollInfo := ""
	if len(allLines) > bodyH {
		scrollInfo = fmt.Sprintf("%d/%d", clampedOffset+1, len(allLines)-bodyH+1)
	}

	suggLines := m.suggestionBlock(innerW)
	sections := navSections()
	activeIdx := sectionDisplayIndex(m.activeSection)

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

		navLines := ui.RenderNav(m.theme, sections, activeIdx, m.focus == FocusNav && m.modeState == ModeNormal, navW)
		pane := ui.JoinTwoPane(m.theme, navLines, visibleLines, navW, contentW, bodyH)
		for _, l := range strings.Split(pane, "\n") {
			frame = append(frame, margin+l)
		}

		if len(suggLines) > 0 {
			frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
			for _, sl := range suggLines {
				frame = append(frame, margin+sl)
			}
		} else {
			frame = append(frame, "")
		}
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+m.bottomBar(innerW, scrollInfo))

	case layoutCompact:
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj.", "", "● Connected", true)
		frame = append(frame, margin+hdr)
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		cnav := ui.RenderCompactNav(m.theme, sections, activeIdx, m.focus == FocusNav && m.modeState == ModeNormal, innerW)
		for _, l := range strings.Split(cnav, "\n") {
			frame = append(frame, margin+l)
		}
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		for _, l := range visibleLines {
			frame = append(frame, margin+l)
		}

		if len(suggLines) > 0 {
			frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
			for _, sl := range suggLines {
				frame = append(frame, margin+sl)
			}
		}
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+m.bottomBar(innerW, scrollInfo))

	default:
		_, num := sectionSpecByID(m.activeSection)
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj. · "+num+"/"+fmt.Sprintf("%02d", len(sections)), "", "●", true)
		frame = append(frame, margin+hdr)
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))

		for _, l := range visibleLines {
			frame = append(frame, margin+l)
		}

		if len(suggLines) > 0 {
			frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
			for _, sl := range suggLines {
				frame = append(frame, margin+sl)
			}
		}
		frame = append(frame, margin+ui.RenderSeparator(m.theme, innerW))
		frame = append(frame, margin+m.bottomBar(innerW, scrollInfo))
	}

	v := tea.NewView(strings.Join(frame, "\n"))
	v.AltScreen = true
	v.WindowTitle = "ravirraj. — Interactive Portfolio"
	return v
}
