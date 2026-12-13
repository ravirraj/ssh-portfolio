package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// Update implements tea.Model with a clear four-stage dispatch flow:
// 1. Global application events
// 2. Screen transitions and lifecycle events
// 3. Active screen dispatch
// 4. Portfolio interaction mode dispatch
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// 1. Global application events (always synchronized regardless of active screen/mode).
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = ui.Clamp(msg.Width, minTermWidth, maxTermWidth)
		}
		if msg.Height > 0 {
			m.height = ui.Clamp(msg.Height, minTermHeight, maxTermHeight)
		}
		if m.screen == ScreenArcade {
			return m, m.arcade.Resize(m.width, m.height)
		}
		m.clampActiveScroll()
		return m, nil

	case tea.ColorProfileMsg:
		m.colorProfile = msg.Profile
		m.theme = ui.NewTheme(m.isDarkBg, m.colorProfile)
		return m, nil

	case tea.BackgroundColorMsg:
		m.isDarkBg = msg.IsDark()
		m.theme = ui.NewTheme(m.isDarkBg, m.colorProfile)
		return m, nil

	case assistantEventMsg:
		cmd := m.handleAssistantEvent(msg)
		return m, cmd

	case assistantDoneMsg:
		m.handleAssistantDone(msg)
		return m, nil

	// 2. Screen transitions and lifecycle events.
	case arcade.ExitMsg:
		m.exitArcade()
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.assistant.cancelActive()
			m.exitArcade()
			m.quitting = true
			return m, tea.Quit
		}
	}

	// 3. Active screen dispatch.
	if m.screen == ScreenArcade {
		return m.updateArcade(msg)
	}

	// 4. Portfolio interaction mode dispatch.
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch m.modeState {
	case ModeSearch:
		return m.updateSearch(keyMsg)
	case ModeCommand:
		return m.updateCommand(keyMsg)
	case ModeHelp:
		return m.updateHelp(keyMsg)
	default:
		return m.updateNormal(keyMsg)
	}
}

func (m *Model) enterMode(mode InteractionMode) {
	m.modeState = mode
	m.cmdLine.reset()
	m.helpScroll = 0
}

func (m *Model) dismissToNormal() {
	m.modeState = ModeNormal
	m.cmdLine.reset()
	m.helpScroll = 0
	m.clampActiveScroll()
}

func (m Model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.activeSection == SectionAskAI && m.focus == FocusContent && m.assistant.client != nil {
		return m.updateAssistantInput(msg)
	}

	switch msg.String() {
	case "q":
		m.assistant.cancelActive()
		m.quitting = true
		return m, tea.Quit

	case "/", "ctrl+k":
		m.enterMode(ModeSearch)
		return m, nil

	case ":":
		m.enterMode(ModeCommand)
		return m, nil

	case "?":
		m.enterMode(ModeHelp)
		return m, nil

	case "tab", "shift+tab":
		if m.focus == FocusNav {
			m.focus = FocusContent
		} else {
			m.focus = FocusNav
		}
		return m, nil

	case "1", "2", "3", "4", "5", "6", "7":
		idx := int(msg.String()[0] - '1')
		if id, ok := sectionByDisplayIndex(idx); ok {
			m.switchSection(id)
		}
		return m, nil

	case "up", "k":
		m.moveUp()
		return m, nil

	case "down", "j":
		m.moveDown()
		return m, nil

	case "pgup":
		m.pageScroll(-1)
		return m, nil

	case "pgdown":
		m.pageScroll(1)
		return m, nil

	case "home":
		m.jumpEdge(true)
		return m, nil

	case "end":
		m.jumpEdge(false)
		return m, nil

	case "enter":
		m.activate()
		return m, nil

	case "esc":
		m.back()
		return m, nil
	}
	return m, nil
}

func (m Model) updateHelp(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "?":
		m.dismissToNormal()
		return m, nil
	case "q":
		m.assistant.cancelActive()
		m.quitting = true
		return m, tea.Quit
	case "up", "k":
		if m.helpScroll > 0 {
			m.helpScroll--
		}
		return m, nil
	case "down", "j":
		m.helpScroll++
		m.clampActiveScroll()
		return m, nil
	case "pgup":
		_, _, bodyH := m.layoutDimensions()
		m.helpScroll = max(0, m.helpScroll-max(1, bodyH-2))
		return m, nil
	case "pgdown":
		_, _, bodyH := m.layoutDimensions()
		m.helpScroll += max(1, bodyH-2)
		m.clampActiveScroll()
		return m, nil
	case "home":
		m.helpScroll = 0
		return m, nil
	case "end":
		m.helpScroll = 1 << 20
		m.clampActiveScroll()
		return m, nil
	}
	return m, nil
}

func applyLineEditKey(c *cmdLine, msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "backspace":
		c.backspace()
		return true
	case "delete":
		c.deleteChar()
		return true
	case "left":
		c.moveLeft()
		return true
	case "right":
		c.moveRight()
		return true
	case "home":
		c.home()
		return true
	case "end":
		c.end()
		return true
	case "space":
		c.insert(" ")
		return true
	}
	if txt := msg.Key().Text; txt != "" {
		c.insert(txt)
		return true
	}
	return false
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	results := m.searchIndex.Query(m.cmdLine.text())
	maxVis := m.maxSuggestionItems(true)

	switch msg.String() {
	case "esc":
		m.dismissToNormal()
		return m, nil
	case "up":
		m.cmdLine.moveSelection(-1, len(results), maxVis)
		return m, nil
	case "down":
		m.cmdLine.moveSelection(1, len(results), maxVis)
		return m, nil
	case "enter":
		if len(results) == 0 {
			return m, nil
		}
		sel := ui.Clamp(m.cmdLine.selected, 0, len(results)-1)
		m.applySearchTarget(results[sel].Entry)
		m.dismissToNormal()
		return m, nil
	}

	applyLineEditKey(&m.cmdLine, msg)
	return m, nil
}

func (m Model) updateCommand(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cmds := m.commands.Suggestions(m.cmdLine.text())
	maxVis := m.maxSuggestionItems(false)

	switch msg.String() {
	case "esc":
		m.dismissToNormal()
		return m, nil
	case "up":
		m.cmdLine.moveSelection(-1, len(cmds), maxVis)
		return m, nil
	case "down":
		m.cmdLine.moveSelection(1, len(cmds), maxVis)
		return m, nil
	case "tab":
		if len(cmds) > 0 {
			sel := ui.Clamp(m.cmdLine.selected, 0, len(cmds)-1)
			m.cmdLine.setText(cmds[sel].Name)
		}
		return m, nil
	case "enter":
		raw := strings.TrimSpace(m.cmdLine.text())
		if raw == "" && !m.cmdLine.selectionMoved {
			m.dismissToNormal()
			return m, nil
		}
		if cmd, ok := m.commands.ResolveExact(raw); ok {
			return m.executeCommand(cmd)
		}
		if m.cmdLine.selectionMoved && len(cmds) > 0 {
			sel := ui.Clamp(m.cmdLine.selected, 0, len(cmds)-1)
			return m.executeCommand(cmds[sel])
		}
		m.cmdLine.errMsg = fmt.Sprintf("Unknown command: :%s", ui.Truncate(raw, 20))
		return m, nil
	}

	applyLineEditKey(&m.cmdLine, msg)
	return m, nil
}

func (m Model) executeCommand(cmd Command) (tea.Model, tea.Cmd) {
	switch cmd.ID {
	case CmdQuit:
		m.assistant.cancelActive()
		m.exitArcade()
		m.quitting = true
		return m, tea.Quit
	case CmdSpace:
		if m.arcadeGuard != nil && !m.arcadeGuard.Acquire() {
			m.cmdLine.errMsg = "Arcade busy (3/3 active)"
			return m, nil
		}
		m.assistant.cancelActive()
		m.dismissToNormal()
		m.enterArcade()
		return m, nil
	case CmdHelp:
		m.dismissToNormal()
		m.enterMode(ModeHelp)
		return m, nil
	default:
		if secID, ok := sectionByCommandID(cmd.ID); ok {
			m.switchSection(secID)
			if secID == SectionProjects {
				m.projects.expanded = false
			} else if secID == SectionOpenSource {
				m.prs.expanded = false
			}
		}
	}
	m.focus = FocusContent
	m.dismissToNormal()
	return m, nil
}
