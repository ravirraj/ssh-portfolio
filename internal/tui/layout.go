package tui

import (
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/ui"
)

type layoutMode int

const (
	layoutTwoPane layoutMode = iota
	layoutCompact
	layoutMinimal
)

const maxWorkspaceWidth = 108

func (m Model) mode() layoutMode {
	if m.width >= 76 && m.height >= 18 {
		return layoutTwoPane
	}
	if m.width >= 48 && m.height >= 14 {
		return layoutCompact
	}
	return layoutMinimal
}

func (m Model) workspaceBounds() (padLeft, innerW int) {
	padX := 2
	if m.width < 48 {
		padX = 1
	}
	avail := ui.Clamp(m.width-2*padX, 16, m.width)
	innerW = ui.Clamp(avail, 16, maxWorkspaceWidth)
	padLeft = max(0, (m.width-innerW)/2)
	return padLeft, innerW
}

func (m Model) maxSuggestionRows() int {
	switch {
	case m.height >= 30:
		return 6
	case m.height >= 22:
		return 4
	case m.height >= 16:
		return 2
	default:
		return 1
	}
}

func (m Model) maxSuggestionItems(isSearch bool) int {
	rows := m.maxSuggestionRows()
	if isSearch && rows >= 3 {
		return rows - 1 // 1 row reserved for SEARCH header
	}
	return rows
}

func (m Model) suggestionBlock(innerW int) []string {
	maxRows := m.maxSuggestionRows()
	switch m.modeState {
	case ModeSearch:
		results := m.searchIndex.Query(m.cmdLine.text())
		return m.cmdLine.renderSearchSuggestions(m.theme, results, innerW, maxRows)
	case ModeCommand:
		cmds := m.commands.Suggestions(m.cmdLine.text())
		return m.cmdLine.renderCommandSuggestions(m.theme, cmds, innerW, maxRows)
	default:
		return nil
	}
}

func (m Model) layoutDimensions() (navW, contentW, bodyH int) {
	_, innerW := m.workspaceBounds()
	suggLines := m.suggestionBlock(innerW)
	suggChrome := 0
	if len(suggLines) > 0 {
		suggChrome = 1 + len(suggLines) // separator + suggestion rows
	}

	switch m.mode() {
	case layoutTwoPane:
		navW = 22
		sepW := 6 // "  │   "
		contentW = ui.Clamp(innerW-navW-sepW, 20, innerW)
		// Two-pane replaces the 1 blank spacer line above the footer with rule + suggLines.
		bodyH = ui.Clamp(m.height-8-len(suggLines), 2, m.height)
		return navW, contentW, bodyH
	case layoutCompact:
		contentW = innerW
		navLines := strings.Count(ui.RenderCompactNav(m.theme, navSections(), sectionDisplayIndex(m.activeSection), m.focus == FocusNav, innerW), "\n") + 1
		bodyH = ui.Clamp(m.height-(5+navLines)-suggChrome, 2, m.height)
		return 0, contentW, bodyH
	default:
		contentW = innerW
		bodyH = ui.Clamp(m.height-4-suggChrome, 2, m.height)
		return 0, contentW, bodyH
	}
}

func (m Model) footerHints() []ui.KeyHint {
	if m.modeState == ModeHelp {
		if m.mode() == layoutMinimal {
			return []ui.KeyHint{
				{Key: "j/k", Desc: "Scroll"},
				{Key: "Esc", Desc: "Close"},
			}
		}
		return []ui.KeyHint{
			{Key: "j/k", Desc: "Scroll"},
			{Key: "PgUp/Dn", Desc: "Page"},
			{Key: "Esc", Desc: "Close"},
		}
	}

	if m.mode() == layoutMinimal {
		return []ui.KeyHint{
			{Key: "1-7", Desc: "Sec"},
			{Key: "/", Desc: "Find"},
			{Key: ":", Desc: "Cmd"},
			{Key: "q", Desc: "Quit"},
		}
	}

	if m.focus == FocusNav {
		return []ui.KeyHint{
			{Key: "Tab", Desc: "Focus"},
			{Key: "j/k", Desc: "Section"},
			{Key: "Enter", Desc: "Open"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
			{Key: "q", Desc: "Quit"},
		}
	}

	switch m.activeSection {
	case SectionOverview:
		return []ui.KeyHint{
			{Key: "Tab", Desc: "Focus"},
			{Key: "j/k", Desc: "Select"},
			{Key: "Enter", Desc: "Jump"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
			{Key: "q", Desc: "Quit"},
		}
	case SectionProjects:
		if m.projects.expanded {
			return []ui.KeyHint{
				{Key: "j/k", Desc: "Scroll"},
				{Key: "PgUp/Dn", Desc: "Page"},
				{Key: "Esc", Desc: "List"},
				{Key: "/", Desc: "Search"},
				{Key: ":", Desc: "Cmd"},
			}
		}
		return []ui.KeyHint{
			{Key: "j/k", Desc: "Select"},
			{Key: "Enter", Desc: "Detail"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
		}
	case SectionOpenSource:
		if m.prs.expanded {
			return []ui.KeyHint{
				{Key: "j/k", Desc: "Scroll"},
				{Key: "PgUp/Dn", Desc: "Page"},
				{Key: "Esc", Desc: "List"},
				{Key: "/", Desc: "Search"},
				{Key: ":", Desc: "Cmd"},
			}
		}
		return []ui.KeyHint{
			{Key: "j/k", Desc: "Select PR"},
			{Key: "Enter", Desc: "Detail"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
		}
	case SectionLinks:
		return []ui.KeyHint{
			{Key: "j/k", Desc: "Select"},
			{Key: "Esc", Desc: "Back"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
		}
	default:
		return []ui.KeyHint{
			{Key: "j/k", Desc: "Scroll"},
			{Key: "PgUp/Dn", Desc: "Page"},
			{Key: "Esc", Desc: "Back"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
		}
	}
}

func (m Model) bottomBar(innerW int, scrollInfo string) string {
	switch m.modeState {
	case ModeSearch:
		return m.cmdLine.renderInputLine(m.theme, "/", innerW, "Esc Cancel")
	case ModeCommand:
		return m.cmdLine.renderInputLine(m.theme, ":", innerW, "Tab Complete · Esc Cancel")
	default:
		if m.activeSection == SectionAskAI && m.focus == FocusContent && m.assistant.client != nil {
			right := "Enter Send · Ctrl+N New · Esc Nav"
			if m.assistant.streaming {
				right = "Ctrl+X Cancel · Esc Nav"
			}
			return m.assistant.input.renderInputLine(m.theme, "> ", innerW, right)
		}
		return ui.RenderFooter(m.theme, m.footerHints(), innerW, scrollInfo)
	}
}
