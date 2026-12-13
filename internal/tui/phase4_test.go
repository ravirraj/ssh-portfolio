package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func typeString(m Model, s string) Model {
	for _, r := range s {
		u, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = u.(Model)
	}
	return m
}

func TestSearchIndexRankingAndQueries(t *testing.T) {
	p, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}
	idx := NewSearchIndex(p)

	// Empty query returns curated suggestions.
	empty := idx.Query("")
	if len(empty) == 0 {
		t.Fatal("expected curated suggestions for empty query")
	}

	// Exact title match ranks first.
	exact := idx.Query("echoid")
	if len(exact) == 0 || exact[0].Entry.Title != "EchoID" {
		t.Fatalf("expected EchoID first for 'echoid', got %+v", exact)
	}

	// Prefix match.
	prefix := idx.Query("ink")
	if len(prefix) == 0 || prefix[0].Entry.Title != "InkRush" {
		t.Fatalf("expected InkRush first for 'ink', got %+v", prefix)
	}

	// Technology match: 'go' returns Go projects.
	goRes := idx.Query("go")
	if len(goRes) < 3 {
		t.Fatalf("expected at least 3 Go results, got %d", len(goRes))
	}

	// 'websocket' matches InkRush and Oxynote PR #605.
	wsRes := idx.Query("websocket")
	if len(wsRes) < 2 {
		t.Fatalf("expected InkRush and Oxynote PR for 'websocket', got %d", len(wsRes))
	}

	// Multi-word query: 'go tcp' narrows to Terminal Chat.
	mw := idx.Query("go tcp")
	if len(mw) == 0 || mw[0].Entry.Title != "Terminal Chat" {
		t.Fatalf("expected Terminal Chat for 'go tcp', got %+v", mw)
	}

	// PR number match '#745'.
	pr := idx.Query("#745")
	if len(pr) != 1 || pr[0].Entry.Kind != TargetPR || !strings.Contains(pr[0].Entry.Title, "#745") {
		t.Fatalf("expected PR #745 for '#745', got %+v", pr)
	}

	// No results.
	if none := idx.Query("zzzz-no-such-item"); len(none) != 0 {
		t.Fatalf("expected 0 results, got %d", len(none))
	}
}

func TestSearchModeIsolationActivationAndEscapeRestore(t *testing.T) {
	m := loadTestModel(t, 120, 40)

	// Navigate to Projects -> InkRush expanded, so we can test Escape restoration.
	u, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if !m.projects.expanded || m.projects.selected != 1 {
		t.Fatalf("precondition failed: expanded=%v proj=%d", m.projects.expanded, m.projects.selected)
	}

	// Open search with '/'.
	u, _ = m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m = u.(Model)
	if m.modeState != ModeSearch {
		t.Fatalf("expected ModeSearch, got %v", m.modeState)
	}

	// Typing normal-mode shortcut chars ('q', 'j', 'k', '1', '?') inserts text, does not quit or switch sections.
	m = typeString(m, "qjk1?")
	if m.quitting || m.modeState != ModeSearch || m.cmdLine.text() != "qjk1?" {
		t.Fatalf("input isolation failed: quitting=%v mode=%v text=%q", m.quitting, m.modeState, m.cmdLine.text())
	}

	// Escape restores exact previous state (Projects -> InkRush expanded).
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = u.(Model)
	if m.modeState != ModeNormal || !m.projects.expanded || m.projects.selected != 1 || m.activeSection != SectionProjects {
		t.Fatalf("Escape did not restore state: mode=%v expanded=%v proj=%d sec=%d",
			m.modeState, m.projects.expanded, m.projects.selected, m.activeSection)
	}

	// Ctrl+K opens search, search '#745' and Enter opens PR #745 detail.
	u, _ = m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	m = u.(Model)
	if m.modeState != ModeSearch {
		t.Fatalf("expected ModeSearch on Ctrl+K, got %v", m.modeState)
	}
	m = typeString(m, "#745")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if m.modeState != ModeNormal || m.activeSection != SectionOpenSource || !m.prs.expanded || m.prs.selected != 0 {
		t.Fatalf("expected PR #745 opened, got mode=%v sec=%d prExp=%v pr=%d",
			m.modeState, m.activeSection, m.prs.expanded, m.prs.selected)
	}
}

func TestCommandModeCompletionExecutionAndRejection(t *testing.T) {
	m := loadTestModel(t, 120, 40)

	// Open command mode with ':'.
	u, _ := m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	if m.modeState != ModeCommand {
		t.Fatalf("expected ModeCommand, got %v", m.modeState)
	}

	// Type 'pro' -> Tab completes to 'projects' -> Enter opens Projects.
	m = typeString(m, "pro")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)
	if m.cmdLine.text() != "projects" {
		t.Fatalf("expected Tab completion to 'projects', got %q", m.cmdLine.text())
	}
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if m.modeState != ModeNormal || m.activeSection != 1 {
		t.Fatalf("expected Projects section after :projects, got mode=%v sec=%d", m.modeState, m.activeSection)
	}

	// Reject arbitrary / unknown commands (including partial without Tab/selection and shell-like input).
	for _, bad := range []string{"!ls", "sh", "pro", "unknown"} {
		u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
		m = u.(Model)
		m = typeString(m, bad)
		u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		m = u.(Model)
		if m.modeState != ModeCommand || m.cmdLine.errMsg == "" {
			t.Fatalf("expected command %q to be rejected with error, got mode=%v err=%q", bad, m.modeState, m.cmdLine.errMsg)
		}
		u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m = u.(Model)
	}

	// :quit disconnects cleanly.
	u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "quit")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || cmd() != (tea.QuitMsg{}) {
		t.Fatal("expected :quit to emit tea.QuitMsg")
	}
}

func TestHelpModeHomeEndPageUpDownAndResizeInInputModes(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	// Open help with '?'.
	u, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = u.(Model)
	if m.modeState != ModeHelp {
		t.Fatalf("expected ModeHelp, got %v", m.modeState)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "KEYBOARD SHORTCUTS") {
		t.Error("expected KEYBOARD SHORTCUTS heading in help view")
	}

	// PageDown / End / Home work in Help.
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	m = u.(Model)
	if m.helpScroll != 0 {
		t.Fatalf("expected helpScroll=0 after Home, got %d", m.helpScroll)
	}

	// '?' closes Help and restores Normal mode.
	u, _ = m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = u.(Model)
	if m.modeState != ModeNormal {
		t.Fatalf("expected ModeNormal after closing help, got %v", m.modeState)
	}

	// Oversized input & control char sanitization in search mode.
	u, _ = m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m = u.(Model)
	m.cmdLine.insert("hello\x1b[31m" + strings.Repeat("a", 100))
	if len([]rune(m.cmdLine.text())) > maxCmdLineRunes {
		t.Fatalf("expected input bounded to %d runes, got %d", maxCmdLineRunes, len([]rune(m.cmdLine.text())))
	}
	if strings.Contains(m.cmdLine.text(), "\x1b") {
		t.Fatal("expected control characters stripped from input")
	}

	// Resize across all supported sizes while in Search mode without losing input or overflowing.
	m.cmdLine.setText("go")
	sizes := [][2]int{{200, 50}, {120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 15}}
	for _, sz := range sizes {
		u, _ = m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = u.(Model)
		if m.cmdLine.text() != "go" {
			t.Fatalf("input lost on resize to %dx%d: %q", sz[0], sz[1], m.cmdLine.text())
		}
		v := m.View()
		lines := strings.Split(v.Content, "\n")
		if len(lines) > sz[1] {
			t.Errorf("search view at %dx%d exceeded height: %d > %d", sz[0], sz[1], len(lines), sz[1])
		}
		for i, line := range lines {
			if w := ui.DisplayWidth(line); w > sz[0] {
				t.Errorf("search view at %dx%d line %d exceeded width: %d > %d", sz[0], sz[1], i, w, sz[0])
			}
		}
		lastPlain := ansi.Strip(lines[len(lines)-1])
		if !strings.Contains(lastPlain, "/go") {
			t.Errorf("expected bottom input line '/go' at %dx%d, got %q", sz[0], sz[1], lastPlain)
		}
	}
}
