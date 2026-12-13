package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func loadTestModel(t *testing.T, w, h int) Model {
	t.Helper()
	data, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}
	return NewModel(data, SessionInfo{Width: w, Height: h})
}

func TestSectionSwitchingAndFocusTransitions(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	// Starts on Overview with Nav focused.
	if m.activeSection != 0 || m.focus != FocusNav {
		t.Fatalf("unexpected initial state: section=%d focus=%v", m.activeSection, m.focus)
	}

	// Keys 1..6 switch sections.
	updated, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = updated.(Model)
	if m.activeSection != 1 {
		t.Fatalf("expected section 1 (Projects), got %d", m.activeSection)
	}

	// Tab switches focus between Nav and Content.
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(Model)
	if m.focus != FocusContent {
		t.Fatalf("expected FocusContent after Tab, got %v", m.focus)
	}

	// Shift+Tab returns to FocusNav.
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m = updated.(Model)
	if m.focus != FocusNav {
		t.Fatalf("expected FocusNav after Shift+Tab, got %v", m.focus)
	}

	// j/k in Nav moves section.
	updated, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = updated.(Model)
	if m.activeSection != 2 {
		t.Fatalf("expected section 2 after j in nav, got %d", m.activeSection)
	}

	// Enter in Nav focuses Content; Esc in Content returns to Nav.
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)
	if m.focus != FocusContent {
		t.Fatalf("expected FocusContent after Enter in nav, got %v", m.focus)
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updated.(Model)
	if m.focus != FocusNav {
		t.Fatalf("expected FocusNav after Esc in content, got %v", m.focus)
	}
}

func TestProjectsSelectionExpandCollapseAndScrollBounds(t *testing.T) {
	m := loadTestModel(t, 80, 24)

	// Switch to Projects and focus content.
	updated, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(Model)

	// Expand EchoID (index 0).
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)
	if !m.projects.expanded || m.projects.selected != 0 {
		t.Fatalf("expected EchoID expanded, got expanded=%v sel=%d", m.projects.expanded, m.projects.selected)
	}
	view := m.View()
	if !strings.Contains(view.Content, "0.12 ms") {
		t.Errorf("expanded EchoID missing 0.12 ms metric:\n%s", view.Content)
	}

	// Scroll down many times and verify scrollOffset stays within bounds and reveals BENCHMARK SCOPE.
	for i := 0; i < 50; i++ {
		updated, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
		m = updated.(Model)
	}
	if m.projects.detailScroll < 0 {
		t.Fatalf("projects.detailScroll became negative: %d", m.projects.detailScroll)
	}
	scrolledView := m.View()
	if !strings.Contains(scrolledView.Content, "BENCHMARK SCOPE") {
		t.Errorf("scrolled EchoID detail missing BENCHMARK SCOPE:\n%s", scrolledView.Content)
	}
	for i := 0; i < 50; i++ {
		updated, _ = m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
		m = updated.(Model)
	}
	if m.projects.detailScroll != 0 {
		t.Fatalf("expected projects.detailScroll 0 after scrolling back up, got %d", m.projects.detailScroll)
	}

	// Esc collapses project detail without leaving FocusContent.
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updated.(Model)
	if m.projects.expanded || m.focus != FocusContent {
		t.Fatalf("expected collapsed project in FocusContent, got expanded=%v focus=%v", m.projects.expanded, m.focus)
	}

	// Move down to InkRush.
	updated, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = updated.(Model)
	if m.projects.selected != 1 {
		t.Fatalf("expected projects.selected=1 (InkRush), got %d", m.projects.selected)
	}

	// Verify all 4 projects expand cleanly with verified details and restore selection on Esc.
	expectedTitles := []string{"EchoID", "InkRush", "Terminal Chat", "Anatomy"}
	for idx, title := range expectedTitles {
		m.projects.selected = idx
		m.projects.expanded = false
		u, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		m = u.(Model)
		if !m.projects.expanded {
			t.Fatalf("expected project %s to expand", title)
		}
		plain := ansi.Strip(m.View().Content)
		if !strings.Contains(plain, title) || !strings.Contains(plain, "OVERVIEW") {
			t.Errorf("project %s detail view incomplete:\n%s", title, plain)
		}
		for s := 0; s < 40; s++ {
			u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
			m = u.(Model)
		}
		scrolled := ansi.Strip(m.View().Content)
		if !strings.Contains(scrolled, "KEY DECISIONS") && !strings.Contains(scrolled, "REPOSITORY") {
			t.Errorf("project %s scrolled detail view missing KEY DECISIONS/REPOSITORY:\n%s", title, scrolled)
		}
		u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m = u.(Model)
		if m.projects.expanded || m.projects.selected != idx {
			t.Fatalf("Esc did not restore project %d selection", idx)
		}
	}
}

func TestOpenSourcePRExpandCollapseAndIndependentScroll(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	// Switch to Open Source and focus content.
	u, _ := m.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)

	// Select PR #605 (5th PR, index 4, under Oxynote).
	for i := 0; i < 4; i++ {
		u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
		m = u.(Model)
	}
	if m.prs.selected != 4 {
		t.Fatalf("expected prs.selected=4, got %d", m.prs.selected)
	}
	savedListScroll := m.scrollOffsets[SectionOpenSource]

	// Expand PR #605.
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if !m.prs.expanded {
		t.Fatal("expected PR detail to expand")
	}
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, "Oxynote · PR #605") || !strings.Contains(plain, "PROBLEM ADDRESSED") {
		t.Errorf("expanded PR #605 missing expected detail:\n%s", plain)
	}

	// Esc restores PR selection and list scroll position.
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = u.(Model)
	if m.prs.expanded || m.prs.selected != 4 || m.scrollOffsets[SectionOpenSource] != savedListScroll {
		t.Fatalf("Esc did not restore PR list state: expanded=%v pr=%d scroll=%d", m.prs.expanded, m.prs.selected, m.scrollOffsets[SectionOpenSource])
	}

	// Independent scroll positions across sections (Resume vs Stack).
	u, _ = m.Update(tea.KeyPressMsg{Code: '5', Text: "5"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = u.(Model)
	resumeScroll := m.scrollOffsets[4]
	if resumeScroll == 0 {
		t.Fatal("expected Resume scroll > 0")
	}

	u, _ = m.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
	m = u.(Model)
	if m.scrollOffsets[3] != 0 || m.scrollOffsets[4] != resumeScroll {
		t.Fatalf("scroll offsets leaked across sections: stack=%d resume=%d", m.scrollOffsets[3], m.scrollOffsets[4])
	}
}

func TestContextualFooterAccuracy(t *testing.T) {
	m := loadTestModel(t, 100, 30)

	// FocusNav footer
	if !strings.Contains(ansi.Strip(m.View().Content), "Enter Open") {
		t.Error("expected 'Enter Open' in nav-focused footer")
	}

	// Projects detail footer
	u, _ := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)
	if !strings.Contains(ansi.Strip(m.View().Content), "Enter Detail") {
		t.Error("expected 'Enter Detail' in projects list footer")
	}
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if !strings.Contains(ansi.Strip(m.View().Content), "Esc List") {
		t.Error("expected 'Esc List' in projects detail footer")
	}
}

func TestResponsiveLayoutsAndRepeatedResizes(t *testing.T) {
	sizes := []struct {
		w, h int
		mode layoutMode
	}{
		{200, 50, layoutTwoPane},
		{120, 40, layoutTwoPane},
		{100, 30, layoutTwoPane},
		{80, 24, layoutTwoPane},
		{60, 20, layoutCompact},
		{40, 15, layoutMinimal},
		{200, 50, layoutTwoPane},
	}

	m := loadTestModel(t, 120, 40)
	for _, sz := range sizes {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		m = updated.(Model)

		if m.mode() != sz.mode {
			t.Errorf("at %dx%d got mode %v, want %v", sz.w, sz.h, m.mode(), sz.mode)
		}

		// Render every section at this size and assert no horizontal overflow and constant separator column.
		padLeft, innerW := m.workspaceBounds()
		navW, _, _ := m.layoutDimensions()
		expectedSepCol := padLeft + navW + 2

		for _, spec := range sectionRegistry {
			m.switchSection(spec.ID)
			sec := spec.ID
			v := m.View()
			lines := strings.Split(v.Content, "\n")
			if len(lines) > sz.h {
				t.Errorf("at %dx%d section %d rendered %d lines (> %d)", sz.w, sz.h, sec, len(lines), sz.h)
			}
			for idx, line := range lines {
				if w := ui.DisplayWidth(line); w > sz.w {
					t.Errorf("at %dx%d section %d line %d overflowed width (%d > %d): %q", sz.w, sz.h, sec, idx, w, sz.w, line)
				}
				if sz.mode == layoutTwoPane {
					plain := ansi.Strip(line)
					if sepPos := strings.IndexRune(plain, '│'); sepPos >= 0 {
						col := ui.DisplayWidth(plain[:sepPos])
						if col != expectedSepCol {
							t.Errorf("at %dx%d section %d line %d separator at col %d, want %d: %q",
								sz.w, sz.h, sec, idx, col, expectedSepCol, plain)
						}
					}
					if ui.DisplayWidth(line) > padLeft+innerW {
						t.Errorf("at %dx%d exceeded constrained workspace %d: %d", sz.w, sz.h, padLeft+innerW, ui.DisplayWidth(line))
					}
				}
			}
		}
	}
}

func TestRepeatedSectionTransitionsAndColorProfiles(t *testing.T) {
	m := loadTestModel(t, 120, 40)

	// Repeatedly cycle all 6 sections.
	for round := 0; round < 3; round++ {
		for k := '1'; k <= '6'; k++ {
			u, _ := m.Update(tea.KeyPressMsg{Code: k, Text: string(k)})
			m = u.(Model)
		}
	}
	if m.activeSection != 5 {
		t.Fatalf("expected activeSection=5, got %d", m.activeSection)
	}

	// Monochrome fallback switches theme.Monochrome and keeps reverse-video / marker styling.
	u, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	m = u.(Model)
	if !m.theme.Monochrome {
		t.Fatal("expected Monochrome=true for ASCII color profile")
	}
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, "▸ 06 Links") {
		t.Errorf("expected clear textual marker in monochrome mode, got:\n%s", plain)
	}

	// Switching to TrueColor disables Monochrome.
	u, _ = m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	m = u.(Model)
	if m.theme.Monochrome {
		t.Fatal("expected Monochrome=false for TrueColor profile")
	}
}

func TestIndependentSessionStateAndQuit(t *testing.T) {
	m1 := loadTestModel(t, 100, 30)
	m2 := loadTestModel(t, 100, 30)

	u1, _ := m1.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
	m1 = u1.(Model)

	if m1.activeSection != 3 || m2.activeSection != 0 {
		t.Fatalf("session state leaked: m1=%d m2=%d", m1.activeSection, m2.activeSection)
	}

	_, quitCmd := m1.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if quitCmd == nil {
		t.Fatal("expected quit command on Ctrl+C")
	}
	if msg := quitCmd(); msg != (tea.QuitMsg{}) {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}
