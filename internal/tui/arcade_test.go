package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
)

func TestHiddenSpaceCommandAndHelpHint(t *testing.T) {
	reg := NewCommandRegistry()
	for _, q := range []string{"", "s", "sp", "space"} {
		for _, c := range reg.Suggestions(q) {
			if c.Name == "space" {
				t.Fatalf("hidden :space command leaked into Suggestions(%q)", q)
			}
		}
	}
	if cmd, ok := reg.ResolveExact("space"); !ok || cmd.ID != CmdSpace {
		t.Fatalf("expected ResolveExact('space') to succeed, got %+v %v", cmd, ok)
	}

	p, _ := portfolio.Load()
	idx := NewSearchIndex(p)
	for _, res := range idx.Query("space") {
		if strings.Contains(strings.ToLower(res.Entry.Title), "asteroid") {
			t.Fatalf("arcade leaked into global search: %+v", res)
		}
	}

	// Help screen includes subtle hint.
	m := NewModel(p, SessionInfo{Width: 100, Height: 30})
	u, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = u.(Model)
	// Scroll to bottom of help to verify hint.
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = u.(Model)
	if !strings.Contains(ansi.Strip(m.View().Content), "Not everything in this terminal is down to earth.") {
		t.Error("help screen missing subtle arcade hint")
	}
}

func TestArcadeEntryStateRestorationSessionIsolationAndLimiter(t *testing.T) {
	p, _ := portfolio.Load()
	lim := arcade.NewLimiter(3)

	// Navigate to Projects -> InkRush before entering :space.
	m1 := NewModel(p, SessionInfo{Width: 100, Height: 30, ArcadeGuard: arcade.NewSessionGuard(lim), ArcadeSeed: 1})
	u, _ := m1.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m1 = u.(Model)
	u, _ = m1.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m1 = u.(Model)
	u, _ = m1.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m1 = u.(Model)

	// Launch :space.
	u, _ = m1.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m1 = u.(Model)
	m1 = typeString(m1, "space")
	u, _ = m1.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m1 = u.(Model)
	if m1.screen != ScreenArcade || lim.Active() != 1 {
		t.Fatalf("expected ScreenArcade and 1 active game, got screen=%v active=%d", m1.screen, lim.Active())
	}

	// Fill remaining 2 slots with m2 and m3; m4 is rejected gracefully.
	enterSpace := func(seed int64) Model {
		m := NewModel(p, SessionInfo{Width: 100, Height: 30, ArcadeGuard: arcade.NewSessionGuard(lim), ArcadeSeed: seed})
		uu, _ := m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
		m = uu.(Model)
		m = typeString(m, "space")
		uu, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		return uu.(Model)
	}
	m2 := enterSpace(2)
	m3 := enterSpace(3)
	m4 := enterSpace(4)
	if m2.screen != ScreenArcade || m3.screen != ScreenArcade || m4.screen != ScreenPortfolio {
		t.Fatalf("expected m2/m3 in arcade and m4 kept in portfolio, got m2=%v m3=%v m4=%v", m2.screen, m3.screen, m4.screen)
	}
	if !strings.Contains(m4.cmdLine.errMsg, "Arcade busy") {
		t.Errorf("expected busy error on 4th session, got %q", m4.cmdLine.errMsg)
	}

	// Esc in m1 returns to exact previous portfolio state and frees slot.
	u, cmd := m1.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m1 = u.(Model)
	if cmd != nil {
		msg := cmd()
		u, _ = m1.Update(msg)
		m1 = u.(Model)
	}
	if m1.screen != ScreenPortfolio || m1.activeSection != SectionProjects || m1.projects.selected != 1 || lim.Active() != 2 {
		t.Fatalf("expected restored portfolio state and active=2, got screen=%v sec=%d proj=%d active=%d",
			m1.screen, m1.activeSection, m1.projects.selected, lim.Active())
	}

	// Clean up m2 and m3.
	m2.exitArcade()
	m3.exitArcade()
	if lim.Active() != 0 {
		t.Fatalf("expected active=0 after exit, got %d", lim.Active())
	}
}
