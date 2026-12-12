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
	ArcadeLimiter      *arcade.Limiter
	ArcadeGuard        *arcade.SessionGuard
	ArcadeSeed         int64
}

var sections = []ui.NavSection{
	{Number: "01", Label: "Overview"},
	{Number: "02", Label: "Projects"},
	{Number: "03", Label: "Open source"},
	{Number: "04", Label: "Stack"},
	{Number: "05", Label: "Resume"},
	{Number: "06", Label: "Links"},
	{Number: "07", Label: "Ask AI"},
}

type savedState struct {
	focus               Focus
	activeSection       int
	scrollOffsets       [7]int
	overviewShortcut    int
	selectedProject     int
	projectExpanded     bool
	projectDetailScroll int
	selectedPR          int
	prExpanded          bool
	prDetailScroll      int
	selectedLink        int
}

// Model is the root Bubble Tea v2 model for a single SSH session.
type Model struct {
	portfolio           portfolio.Portfolio
	searchIndex         SearchIndex
	commands            CommandRegistry
	theme               ui.Theme
	isDarkBg            bool
	colorProfile        colorprofile.Profile
	screen              Screen
	modeState           InteractionMode
	saved               *savedState
	cmdLine             cmdLine
	assistant           assistantState
	arcade              arcade.Model
	arcadeGuard         *arcade.SessionGuard
	arcadeSeed          int64
	arcadeInitialized   bool
	helpScroll          int
	focus               Focus
	activeSection       int
	scrollOffsets       [7]int
	overviewShortcut    int
	selectedProject     int
	projectExpanded     bool
	projectDetailScroll int
	selectedPR          int
	prExpanded          bool
	prDetailScroll      int
	selectedLink        int
	width               int
	height              int
	quitting            bool
}

// NewModel creates an independent TUI model instance for an SSH session.
func NewModel(p portfolio.Portfolio, sess SessionInfo) Model {
	return NewModelWithIndex(p, NewSearchIndex(p), sess)
}

const (
	minTermWidth  = 1
	maxTermWidth  = 400
	minTermHeight = 1
	maxTermHeight = 120
)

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
	guard := sess.ArcadeGuard
	if guard == nil && sess.ArcadeLimiter != nil {
		guard = arcade.NewSessionGuard(sess.ArcadeLimiter)
	}
	return Model{
		portfolio:    p,
		searchIndex:  idx,
		commands:     NewCommandRegistry(),
		theme:        ui.DefaultTheme(),
		isDarkBg:     true,
		colorProfile: colorprofile.TrueColor,
		screen:       ScreenPortfolio,
		modeState:    ModeNormal,
		focus:        FocusNav,
		width:        w,
		height:       h,
		arcadeGuard:  guard,
		arcadeSeed:   seed,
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

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = ui.Clamp(msg.Width, minTermWidth, maxTermWidth)
		}
		if msg.Height > 0 {
			m.height = ui.Clamp(msg.Height, minTermHeight, maxTermHeight)
		}
		if m.screen == ScreenArcade {
			cmd := m.arcade.Resize(m.width, m.height)
			return m, cmd
		}
		m.clampActiveScroll()
		return m, nil

	case arcade.ExitMsg:
		m.exitArcade()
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
		m.applyAssistantEvent(msg)
		// Coalesce any already-buffered events in streamCh to avoid per-token renders.
		for m.assistant.streamCh != nil {
			select {
			case nextMsg, ok := <-m.assistant.streamCh:
				if !ok {
					m.assistant.streamCh = nil
				} else if ev, isEv := nextMsg.(assistantEventMsg); isEv {
					m.applyAssistantEvent(ev)
					continue
				} else if done, isDone := nextMsg.(assistantDoneMsg); isDone {
					m.applyAssistantDone(done)
					return m, nil
				}
			default:
				return m, waitForAssistantMsg(m.assistant.streamCh)
			}
		}
		return m, nil

	case assistantDoneMsg:
		m.applyAssistantDone(msg)
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.assistant.cancelActive()
			m.exitArcade()
			m.quitting = true
			return m, tea.Quit
		}

		if m.screen == ScreenArcade {
			var cmd tea.Cmd
			m.arcade, cmd = m.arcade.Update(msg)
			return m, cmd
		}

		switch m.modeState {
		case ModeSearch:
			return m.updateSearch(msg)
		case ModeCommand:
			return m.updateCommand(msg)
		case ModeHelp:
			return m.updateHelp(msg)
		default:
			return m.updateNormal(msg)
		}
	default:
		if m.screen == ScreenArcade {
			var cmd tea.Cmd
			m.arcade, cmd = m.arcade.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m *Model) snapshotState() {
	cp := savedState{
		focus:               m.focus,
		activeSection:       m.activeSection,
		scrollOffsets:       m.scrollOffsets,
		overviewShortcut:    m.overviewShortcut,
		selectedProject:     m.selectedProject,
		projectExpanded:     m.projectExpanded,
		projectDetailScroll: m.projectDetailScroll,
		selectedPR:          m.selectedPR,
		prExpanded:          m.prExpanded,
		prDetailScroll:      m.prDetailScroll,
		selectedLink:        m.selectedLink,
	}
	m.saved = &cp
}

func (m *Model) restoreState() {
	if m.saved == nil {
		return
	}
	s := *m.saved
	m.focus = s.focus
	m.activeSection = s.activeSection
	m.scrollOffsets = s.scrollOffsets
	m.overviewShortcut = s.overviewShortcut
	m.selectedProject = s.selectedProject
	m.projectExpanded = s.projectExpanded
	m.projectDetailScroll = s.projectDetailScroll
	m.selectedPR = s.selectedPR
	m.prExpanded = s.prExpanded
	m.prDetailScroll = s.prDetailScroll
	m.selectedLink = s.selectedLink
	m.saved = nil
}

func (m *Model) enterMode(mode InteractionMode) {
	if m.modeState == ModeNormal {
		m.snapshotState()
	}
	m.modeState = mode
	m.cmdLine.reset()
	m.helpScroll = 0
}

func (m *Model) dismissToNormal(restore bool) {
	if restore {
		m.restoreState()
	} else {
		m.saved = nil
	}
	m.modeState = ModeNormal
	m.cmdLine.reset()
	m.helpScroll = 0
	m.clampActiveScroll()
}

func (m Model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.activeSection == 6 && m.focus == FocusContent && m.assistant.client != nil {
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
		m.switchSection(idx)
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
	default:
		if m.screen == ScreenArcade {
			var cmd tea.Cmd
			m.arcade, cmd = m.arcade.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) updateHelp(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "?":
		m.dismissToNormal(true)
		return m, nil
	case "q":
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
	default:
		if m.screen == ScreenArcade {
			var cmd tea.Cmd
			m.arcade, cmd = m.arcade.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m *Model) handleInputEditKey(msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "backspace":
		m.cmdLine.backspace()
		return true
	case "delete":
		m.cmdLine.deleteChar()
		return true
	case "left":
		m.cmdLine.moveLeft()
		return true
	case "right":
		m.cmdLine.moveRight()
		return true
	case "home":
		m.cmdLine.home()
		return true
	case "end":
		m.cmdLine.end()
		return true
	case "space":
		m.cmdLine.insert(" ")
		return true
	}
	if txt := msg.Key().Text; txt != "" {
		m.cmdLine.insert(txt)
		return true
	}
	return false
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	results := m.searchIndex.Query(m.cmdLine.text())
	maxVis := m.maxSuggestionItems(true)

	switch msg.String() {
	case "esc":
		m.dismissToNormal(true)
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
		m.dismissToNormal(false)
		return m, nil
	}

	m.handleInputEditKey(msg)
	return m, nil
}

func (m *Model) applySearchTarget(entry SearchEntry) {
	m.focus = FocusContent
	switch entry.Kind {
	case TargetSection:
		m.activeSection = entry.SectionIdx
		m.projectExpanded = false
		m.prExpanded = false
		m.scrollOffsets[entry.SectionIdx] = 0
	case TargetProject:
		m.activeSection = 1
		m.selectedProject = ui.Clamp(entry.ProjectIdx, 0, max(0, len(m.portfolio.Projects)-1))
		m.projectExpanded = true
		m.projectDetailScroll = 0
		m.prExpanded = false
	case TargetPR:
		m.activeSection = 2
		m.selectedPR = ui.Clamp(entry.PRFlatIdx, 0, max(0, m.portfolio.DocumentedPRCount()-1))
		m.prExpanded = true
		m.prDetailScroll = 0
		m.projectExpanded = false
	}
}

func (m Model) updateCommand(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cmds := m.commands.Suggestions(m.cmdLine.text())
	maxVis := m.maxSuggestionItems(false)

	switch msg.String() {
	case "esc":
		m.dismissToNormal(true)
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
			m.dismissToNormal(true)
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

	m.handleInputEditKey(msg)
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
		m.dismissToNormal(false)
		m.enterArcade()
		return m, nil
	case CmdHelp:
		m.dismissToNormal(false)
		m.enterMode(ModeHelp)
		return m, nil
	case CmdOverview:
		m.switchSection(0)
	case CmdProjects:
		m.switchSection(1)
		m.projectExpanded = false
	case CmdOpenSource:
		m.switchSection(2)
		m.prExpanded = false
	case CmdStack:
		m.switchSection(3)
	case CmdResume:
		m.switchSection(4)
	case CmdLinks:
		m.switchSection(5)
	case CmdAsk:
		m.switchSection(6)
	}
	m.focus = FocusContent
	m.dismissToNormal(false)
	return m, nil
}

func (m *Model) switchSection(idx int) {
	if idx < 0 || idx >= len(sections) {
		return
	}
	if m.activeSection == 6 && idx != 6 {
		m.assistant.cancelActive()
	}
	m.activeSection = idx
	m.clampActiveScroll()
}

func (m *Model) isAtBottom(sec int) bool {
	_, contentW, bodyH := m.layoutDimensions()
	lines := m.renderSectionContent(contentW)
	maxOffset := max(0, len(lines)-bodyH)
	return m.scrollOffsets[sec] >= maxOffset
}

func (m *Model) scrollToBottom(sec int) {
	_, contentW, bodyH := m.layoutDimensions()
	lines := m.renderSectionContent(contentW)
	m.scrollOffsets[sec] = max(0, len(lines)-bodyH)
}

func (m *Model) applyAssistantEvent(msg assistantEventMsg) {
	if msg.reqID != m.assistant.reqSeq || len(m.assistant.turns) == 0 {
		return
	}
	wasBottom := m.isAtBottom(6)
	turn := &m.assistant.turns[len(m.assistant.turns)-1]

	switch msg.event.Type {
	case "delta":
		safe, nextPending := ui.SanitizeStreamChunk(turn.pending, msg.event.Delta)
		turn.pending = nextPending
		if safe != "" && len(turn.answer) < assistant.MaxAnswerChars {
			rem := assistant.MaxAnswerChars - len(turn.answer)
			if len(safe) > rem {
				safe = safe[:rem]
			}
			turn.answer += safe
		}
	case "citations":
		turn.citations = msg.event.Sources
		if len(msg.event.SuggestedFollowUps) > 0 {
			turn.followUps = msg.event.SuggestedFollowUps
		}
	case "done":
		if len(msg.event.SuggestedFollowUps) > 0 {
			turn.followUps = msg.event.SuggestedFollowUps
		}
	}

	if wasBottom && m.activeSection == 6 {
		m.scrollToBottom(6)
	}
}

func (m *Model) applyAssistantDone(msg assistantDoneMsg) {
	if msg.reqID != m.assistant.reqSeq {
		return
	}
	wasBottom := m.isAtBottom(6)
	m.assistant.streaming = false
	m.assistant.cancel = nil
	m.assistant.streamCh = nil

	if len(m.assistant.turns) > 0 {
		turn := &m.assistant.turns[len(m.assistant.turns)-1]
		turn.pending = ""
		if msg.err == nil {
			turn.completed = true
		} else {
			turn.completed = false
			turn.errText = ui.SanitizeText(msg.err.Error())
		}
	}
	if wasBottom && m.activeSection == 6 {
		m.scrollToBottom(6)
	}
}

func (m Model) updateAssistantInput(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab", "shift+tab":
		m.focus = FocusNav
		return m, nil
	case "esc":
		if m.assistant.streaming {
			m.assistant.cancelActive()
			return m, nil
		}
		m.focus = FocusNav
		return m, nil
	case "ctrl+x":
		if m.assistant.streaming {
			m.assistant.cancelActive()
		}
		return m, nil
	case "ctrl+n":
		m.assistant.clearConversation()
		m.scrollOffsets[6] = 0
		return m, nil
	case "up":
		if m.scrollOffsets[6] > 0 {
			m.scrollOffsets[6]--
		}
		return m, nil
	case "down":
		m.scrollOffsets[6]++
		m.clampActiveScroll()
		return m, nil
	case "pgup":
		m.pageScroll(-1)
		return m, nil
	case "pgdown":
		m.pageScroll(1)
		return m, nil
	case "enter":
		if m.assistant.streaming {
			return m, nil
		}
		q := strings.TrimSpace(m.assistant.input.text())
		if q == "" {
			return m, nil
		}
		m.assistant.input.reset()
		cmd := m.assistant.startRequest(q)
		m.scrollToBottom(6)
		return m, cmd
	}

	switch msg.String() {
	case "backspace":
		m.assistant.input.backspace()
	case "delete":
		m.assistant.input.deleteChar()
	case "left":
		m.assistant.input.moveLeft()
	case "right":
		m.assistant.input.moveRight()
	case "home":
		m.assistant.input.home()
	case "end":
		m.assistant.input.end()
	case "space":
		m.assistant.input.insert(" ")
	default:
		if txt := msg.Key().Text; txt != "" {
			m.assistant.input.insert(txt)
		}
	}
	return m, nil
}

func (m *Model) activate() {
	if m.focus == FocusNav {
		m.focus = FocusContent
		return
	}

	switch m.activeSection {
	case 0:
		if m.overviewShortcut == 0 {
			m.switchSection(1)
		} else {
			m.switchSection(2)
		}
	case 1:
		if len(m.portfolio.Projects) > 0 && !m.projectExpanded {
			m.projectExpanded = true
			m.projectDetailScroll = 0
		}
	case 2:
		if m.portfolio.DocumentedPRCount() > 0 && !m.prExpanded {
			m.prExpanded = true
			m.prDetailScroll = 0
		}
	}
}

func (m *Model) back() {
	if m.activeSection == 1 && m.projectExpanded {
		m.projectExpanded = false
		m.projectDetailScroll = 0
		return
	}
	if m.activeSection == 2 && m.prExpanded {
		m.prExpanded = false
		m.prDetailScroll = 0
		return
	}
	if m.focus == FocusContent {
		m.focus = FocusNav
	}
}

func (m *Model) moveUp() {
	if m.focus == FocusNav {
		if m.activeSection > 0 {
			m.switchSection(m.activeSection - 1)
		}
		return
	}

	switch m.activeSection {
	case 0:
		if m.overviewShortcut > 0 {
			m.overviewShortcut--
		} else if m.scrollOffsets[0] > 0 {
			m.scrollOffsets[0]--
		}
	case 1:
		if m.projectExpanded {
			if m.projectDetailScroll > 0 {
				m.projectDetailScroll--
			}
		} else if m.selectedProject > 0 {
			m.selectedProject--
			m.ensureSelectionVisible(1)
		}
	case 2:
		if m.prExpanded {
			if m.prDetailScroll > 0 {
				m.prDetailScroll--
			}
		} else if m.selectedPR > 0 {
			m.selectedPR--
			m.ensureSelectionVisible(2)
		}
	case 5:
		if m.selectedLink > 0 {
			m.selectedLink--
		}
	default:
		if m.scrollOffsets[m.activeSection] > 0 {
			m.scrollOffsets[m.activeSection]--
		}
	}
}

func (m *Model) moveDown() {
	if m.focus == FocusNav {
		if m.activeSection < len(sections)-1 {
			m.switchSection(m.activeSection + 1)
		}
		return
	}

	switch m.activeSection {
	case 0:
		if m.overviewShortcut < 1 {
			m.overviewShortcut++
			m.ensureSelectionVisible(0)
		} else {
			m.scrollOffsets[0]++
			m.clampActiveScroll()
		}
	case 1:
		if m.projectExpanded {
			m.projectDetailScroll++
			m.clampActiveScroll()
		} else if m.selectedProject < len(m.portfolio.Projects)-1 {
			m.selectedProject++
			m.ensureSelectionVisible(1)
		}
	case 2:
		if m.prExpanded {
			m.prDetailScroll++
			m.clampActiveScroll()
		} else if m.selectedPR < m.portfolio.DocumentedPRCount()-1 {
			m.selectedPR++
			m.ensureSelectionVisible(2)
		}
	case 5:
		if m.selectedLink < len(m.portfolio.Links)-1 {
			m.selectedLink++
		}
	default:
		m.scrollOffsets[m.activeSection]++
		m.clampActiveScroll()
	}
}

func (m *Model) pageScroll(dir int) {
	if m.focus == FocusNav {
		return
	}
	_, _, bodyH := m.layoutDimensions()
	step := max(1, bodyH-2)
	ptr := m.activeScrollPtr()
	*ptr += dir * step
	m.clampActiveScroll()
}

func (m *Model) jumpEdge(top bool) {
	if m.focus == FocusNav {
		if top {
			m.switchSection(0)
		} else {
			m.switchSection(len(sections) - 1)
		}
		return
	}

	if m.activeSection == 1 && !m.projectExpanded {
		if top {
			m.selectedProject = 0
		} else {
			m.selectedProject = max(0, len(m.portfolio.Projects)-1)
		}
		m.ensureSelectionVisible(1)
		return
	}
	if m.activeSection == 2 && !m.prExpanded {
		if top {
			m.selectedPR = 0
		} else {
			m.selectedPR = max(0, m.portfolio.DocumentedPRCount()-1)
		}
		m.ensureSelectionVisible(2)
		return
	}
	if m.activeSection == 5 {
		if top {
			m.selectedLink = 0
		} else {
			m.selectedLink = max(0, len(m.portfolio.Links)-1)
		}
		return
	}

	ptr := m.activeScrollPtr()
	if top {
		*ptr = 0
	} else {
		*ptr = 1 << 20
		m.clampActiveScroll()
	}
}

func (m *Model) activeScrollPtr() *int {
	if m.modeState == ModeHelp {
		return &m.helpScroll
	}
	if m.activeSection == 1 && m.projectExpanded {
		return &m.projectDetailScroll
	}
	if m.activeSection == 2 && m.prExpanded {
		return &m.prDetailScroll
	}
	return &m.scrollOffsets[m.activeSection]
}

func (m *Model) clampActiveScroll() {
	_, contentW, bodyH := m.layoutDimensions()
	var lines []string
	if m.modeState == ModeHelp {
		lines = m.renderHelp(contentW)
	} else {
		lines = m.renderSectionContent(contentW)
	}
	maxOffset := len(lines) - bodyH
	if maxOffset < 0 {
		maxOffset = 0
	}
	ptr := m.activeScrollPtr()
	*ptr = ui.Clamp(*ptr, 0, maxOffset)
}

func (m *Model) ensureSelectionVisible(sec int) {
	_, contentW, bodyH := m.layoutDimensions()
	lines, selStart, selEnd := m.renderSectionContentWithSelection(contentW)
	if selStart < 0 || bodyH <= 0 {
		return
	}
	off := m.scrollOffsets[sec]
	if selStart < off {
		off = selStart
	} else if selEnd >= off+bodyH {
		off = selEnd - bodyH + 1
	}
	maxOffset := len(lines) - bodyH
	if maxOffset < 0 {
		maxOffset = 0
	}
	m.scrollOffsets[sec] = ui.Clamp(off, 0, maxOffset)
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
		navLines := strings.Count(ui.RenderCompactNav(m.theme, sections, m.activeSection, m.focus == FocusNav, innerW), "\n") + 1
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
	case 0:
		return []ui.KeyHint{
			{Key: "Tab", Desc: "Focus"},
			{Key: "j/k", Desc: "Select"},
			{Key: "Enter", Desc: "Jump"},
			{Key: "/", Desc: "Search"},
			{Key: ":", Desc: "Cmd"},
			{Key: "?", Desc: "Help"},
			{Key: "q", Desc: "Quit"},
		}
	case 1:
		if m.projectExpanded {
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
	case 2:
		if m.prExpanded {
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
	case 5:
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
		if m.activeSection == 6 && m.focus == FocusContent && m.assistant.client != nil {
			right := "Enter Send · Ctrl+N New · Esc Nav"
			if m.assistant.streaming {
				right = "Ctrl+X Cancel · Esc Nav"
			}
			return m.assistant.input.renderInputLine(m.theme, "> ", innerW, right)
		}
		return ui.RenderFooter(m.theme, m.footerHints(), innerW, scrollInfo)
	}
}

func (m *Model) enterArcade() {
	if !m.arcadeInitialized {
		m.arcade = arcade.NewModel(m.arcadeSeed, m.width, m.height, arcade.DefaultFPS)
		m.arcade.ASCIIFallback = m.colorProfile <= colorprofile.ASCII
		m.arcadeInitialized = true
	} else {
		m.arcade.Engine.Reset(false)
		_ = m.arcade.Resize(m.width, m.height)
	}
	m.screen = ScreenArcade
}

func (m *Model) exitArcade() {
	if m.arcadeInitialized {
		m.arcade.Stop()
	}
	if m.arcadeGuard != nil {
		m.arcadeGuard.Release()
	}
	m.screen = ScreenPortfolio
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

		navLines := ui.RenderNav(m.theme, sections, m.activeSection, m.focus == FocusNav && m.modeState == ModeNormal, navW)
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

		cnav := ui.RenderCompactNav(m.theme, sections, m.activeSection, m.focus == FocusNav && m.modeState == ModeNormal, innerW)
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
		sec := sections[m.activeSection]
		hdr := ui.RenderHeader(m.theme, innerW, "ravirraj. · "+sec.Number+"/"+fmt.Sprintf("%02d", len(sections)), "", "●", true)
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
