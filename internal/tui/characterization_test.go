package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
)

func TestCharacterizationAllSevenSectionsNavigation(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	expectedHeadings := []string{
		"01", "Overview",
		"02", "Projects",
		"03", "Open source",
		"04", "Stack",
		"05", "Resume",
		"06", "Links",
		"07", "Ask AI",
	}

	for i := 0; i < 7; i++ {
		key := rune('1' + i)
		u, _ := m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
		m = u.(Model)
		plain := ansi.Strip(m.View().Content)
		num := expectedHeadings[i*2]
		label := expectedHeadings[i*2+1]
		if !strings.Contains(plain, num) || !strings.Contains(plain, label) {
			t.Errorf("section %d missing heading %s %s", i+1, num, label)
		}
	}
}

func TestCharacterizationOverlayCancellationPreservesState(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	// Navigate to Projects -> InkRush (index 1), expand, and scroll down.
	u, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	for i := 0; i < 3; i++ {
		u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
		m = u.(Model)
	}
	beforeView := ansi.Strip(m.View().Content)

	// Command mode cancel via Esc.
	u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "resume")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = u.(Model)
	if after := ansi.Strip(m.View().Content); after != beforeView {
		t.Error("Esc from command mode did not preserve view")
	}

	// Command mode cancel via empty Enter.
	u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if after := ansi.Strip(m.View().Content); after != beforeView {
		t.Error("empty Enter from command mode did not preserve view")
	}

	// Help mode entry and exit via Esc.
	u, _ = m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = u.(Model)
	if !strings.Contains(ansi.Strip(m.View().Content), "KEYBOARD SHORTCUTS") {
		t.Error("expected help view")
	}
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = u.(Model)
	if after := ansi.Strip(m.View().Content); after != beforeView {
		t.Error("Esc from help mode did not preserve view")
	}
}

func TestCharacterizationGlobalCtrlCFromAllModesAndArcade(t *testing.T) {
	p, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}

	modes := []struct {
		name  string
		setup func(Model) Model
	}{
		{"normal", func(m Model) Model { return m }},
		{"search", func(m Model) Model {
			u, _ := m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
			return u.(Model)
		}},
		{"command", func(m Model) Model {
			u, _ := m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
			return u.(Model)
		}},
		{"help", func(m Model) Model {
			u, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
			return u.(Model)
		}},
	}

	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.setup(NewModel(p, SessionInfo{Width: 100, Height: 30}))
			u, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			m = u.(Model)
			if !m.quitting || cmd == nil || cmd() != (tea.QuitMsg{}) {
				t.Fatalf("Ctrl+C in %s did not quit cleanly", tc.name)
			}
		})
	}

	// Ctrl+C from ScreenArcade must release the session guard and quit.
	lim := arcade.NewLimiter(1)
	guard := arcade.NewSessionGuard(lim)
	m := NewModel(p, SessionInfo{Width: 100, Height: 30, ArcadeGuard: guard})
	u, _ := m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "space")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if lim.Active() != 1 {
		t.Fatalf("expected active=1, got %d", lim.Active())
	}

	u, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	m = u.(Model)
	if !m.quitting || cmd == nil || cmd() != (tea.QuitMsg{}) {
		t.Fatal("Ctrl+C in arcade did not quit")
	}
	if lim.Active() != 0 {
		t.Fatalf("Ctrl+C in arcade leaked admission slot: active=%d", lim.Active())
	}
}

func TestSectionRegistryDisplayOrderIndependence(t *testing.T) {
	orig := append([]SectionSpec(nil), sectionRegistry...)
	defer func() { sectionRegistry = orig }()

	// Move SectionProjects from index 1 to index 3 (swapping with SectionStack).
	sectionRegistry[1], sectionRegistry[3] = sectionRegistry[3], sectionRegistry[1]

	p, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}
	m := NewModel(p, SessionInfo{Width: 100, Height: 30})

	// Key '2' now selects display index 1 (SectionStack).
	u, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = u.(Model)
	if m.activeSection != SectionStack {
		t.Fatalf("expected SectionStack at key '2' after reorder, got %v", m.activeSection)
	}

	// :projects still routes to SectionProjects regardless of display position.
	u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "projects")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if m.activeSection != SectionProjects {
		t.Fatalf("expected :projects to open SectionProjects, got %v", m.activeSection)
	}

	// Search for EchoID still opens SectionProjects and expands project 0.
	u, _ = m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m = u.(Model)
	m = typeString(m, "echoid")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if m.activeSection != SectionProjects || !m.projects.expanded || m.projects.selected != 0 {
		t.Fatalf("search target broken after reorder: sec=%v exp=%v sel=%d",
			m.activeSection, m.projects.expanded, m.projects.selected)
	}
}

func TestArcadeResizeRecoveryInTUI(t *testing.T) {
	p, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}
	lim := arcade.NewLimiter(1)
	m := NewModel(p, SessionInfo{
		Width:       100,
		Height:      30,
		ArcadeGuard: arcade.NewSessionGuard(lim),
	})

	// Enter arcade and launch.
	u, _ := m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "space")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	u, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m = u.(Model)
	if m.arcade.Engine.State != arcade.StatePlaying || cmd == nil || lim.Active() != 1 {
		t.Fatalf("launch failed: state=%v cmd=%v active=%d", m.arcade.Engine.State, cmd != nil, lim.Active())
	}

	// Narrow/short resize suspends gameplay and releases slot.
	u, _ = m.Update(tea.WindowSizeMsg{Width: 30, Height: 12})
	m = u.(Model)
	if m.width != 30 || m.height != 12 {
		t.Fatalf("global dimensions not synced in arcade: %dx%d", m.width, m.height)
	}
	if m.arcade.Engine.State != arcade.StatePaused || lim.Active() != 0 {
		t.Fatalf("expected paused with slot released, state=%v active=%d", m.arcade.Engine.State, lim.Active())
	}

	// Wide resize keeps paused state.
	u, resCmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = u.(Model)
	if m.width != 100 || m.height != 30 {
		t.Fatalf("global dimensions not restored: %dx%d", m.width, m.height)
	}
	if m.arcade.Engine.State != arcade.StatePaused || resCmd != nil {
		t.Fatalf("expected paused with no auto-tick, state=%v cmd=%v", m.arcade.Engine.State, resCmd != nil)
	}

	// Explicit resume reacquires slot and starts tick chain.
	u, resumeCmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	m = u.(Model)
	if m.arcade.Engine.State != arcade.StatePlaying || resumeCmd == nil || lim.Active() != 1 {
		t.Fatalf("resume failed: state=%v cmd=%v active=%d", m.arcade.Engine.State, resumeCmd != nil, lim.Active())
	}
}
