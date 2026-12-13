package arcade

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func TestComputeLayoutBoundariesAndInvariants(t *testing.T) {
	// Exact minimum dimensions (34x15).
	minLay := ComputeLayout(MinTermWidth, MinTermHeight)
	if !minLay.CanFit || minLay.FieldCols != MinFieldCols || minLay.FieldRows != MinFieldRows {
		t.Fatalf("expected exact min %dx%d to fit with %dx%d field, got %+v",
			MinTermWidth, MinTermHeight, MinFieldCols, MinFieldRows, minLay)
	}
	if minLay.BoxWidth != MinFieldCols+minLay.BorderCols || minLay.BoxWidth > MinTermWidth {
		t.Fatalf("box width invariant failed: %+v", minLay)
	}

	// Below minimum width or height.
	if lay := ComputeLayout(MinTermWidth-1, MinTermHeight); lay.CanFit {
		t.Fatalf("expected width %d to fail CanFit", MinTermWidth-1)
	}
	if lay := ComputeLayout(MinTermWidth, MinTermHeight-1); lay.CanFit {
		t.Fatalf("expected height %d to fail CanFit", MinTermHeight-1)
	}

	// Large terminal clamps to MaxFieldCols x MaxFieldRows.
	large := ComputeLayout(200, 50)
	if !large.CanFit || large.FieldCols != MaxFieldCols || large.FieldRows != MaxFieldRows {
		t.Fatalf("expected large terminal to clamp to %dx%d, got %+v", MaxFieldCols, MaxFieldRows, large)
	}
	if large.PadLeft != (200-large.BoxWidth)/2 {
		t.Fatalf("expected centered PadLeft=%d, got %d", (200-large.BoxWidth)/2, large.PadLeft)
	}

	// Render at exact minimum and verify no overflow.
	theme := ui.DefaultTheme()
	m := NewModel(1, MinTermWidth, MinTermHeight, DefaultFPS)
	out := m.View(theme)
	lines := strings.Split(out, "\n")
	if len(lines) > MinTermHeight {
		t.Fatalf("rendered %d lines > %d", len(lines), MinTermHeight)
	}
	for i, l := range lines {
		if w := ui.DisplayWidth(l); w > MinTermWidth {
			t.Fatalf("line %d overflowed %d: %d", i, MinTermWidth, w)
		}
	}
}

func TestArcadeNarrowToWideResizeFreezeRegression(t *testing.T) {
	lim := NewLimiter(1)
	guard := NewSessionGuard(lim)
	if !guard.Acquire() {
		t.Fatal("expected initial guard acquire to succeed")
	}

	m := NewModel(42, 100, 30, DefaultFPS)
	m.Guard = guard

	// Launch game.
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.Engine.State != StatePlaying || cmd == nil {
		t.Fatalf("expected StatePlaying with tick cmd, got state=%v cmd=%v", m.Engine.State, cmd != nil)
	}
	if lim.Active() != 1 {
		t.Fatalf("expected active=1, got %d", lim.Active())
	}

	// Advance state and record score/wave/hull.
	m.Engine.Score = 150
	m.Engine.Wave = 2
	m.Engine.Ship.Hull = 2
	prevSeq := m.tickSeq

	// Resize to undersized terminal (30x12).
	_ = m.Resize(30, 12)

	// 1. Undersized terminal suspends active gameplay, invalidates ticks, and releases slot.
	if m.Engine.State != StatePaused {
		t.Fatalf("expected StatePaused on undersized resize, got %v", m.Engine.State)
	}
	if m.tickSeq == prevSeq {
		t.Fatal("expected tickSeq to advance on undersized resize")
	}
	if lim.Active() != 0 {
		t.Fatalf("expected admission slot released on undersized resize, active=%d", lim.Active())
	}

	// 2. Old tick message is rejected.
	m, staleCmd := m.Update(tickMsg{seq: prevSeq})
	if staleCmd != nil {
		t.Fatal("expected stale tickMsg to be ignored")
	}

	// 3. Score, hull, wave are preserved.
	if m.Engine.Score != 150 || m.Engine.Wave != 2 || m.Engine.Ship.Hull != 2 {
		t.Fatalf("simulation state lost on resize: score=%d wave=%d hull=%d",
			m.Engine.Score, m.Engine.Wave, m.Engine.Ship.Hull)
	}

	// 4. Resize back to playable terminal (100x30): displays paused state.
	resCmd := m.Resize(100, 30)
	if resCmd != nil {
		t.Fatal("expected no auto-resume tick on resize back to playable")
	}
	if m.Engine.State != StatePaused {
		t.Fatalf("expected StatePaused after returning to playable terminal, got %v", m.Engine.State)
	}

	// 5. Capacity rejection leaves game paused and starts no ticks.
	otherGuard := NewSessionGuard(lim)
	if !otherGuard.Acquire() {
		t.Fatal("expected otherGuard to acquire sole slot")
	}
	m, capCmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.Engine.State != StatePaused || capCmd != nil || !m.CapacityErr {
		t.Fatalf("expected capacity rejection to keep paused with no tick, state=%v cmd=%v capErr=%v",
			m.Engine.State, capCmd != nil, m.CapacityErr)
	}
	if !strings.Contains(ansi.Strip(m.View(ui.DefaultTheme())), "ARCADE BUSY") {
		t.Error("expected busy notice when resume rejected due to capacity")
	}

	// 6. Freeing slot allows explicit resume ('p') to reacquire and start exactly one tick chain.
	otherGuard.Release()
	m, resumeCmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.Engine.State != StatePlaying || resumeCmd == nil || lim.Active() != 1 || m.CapacityErr {
		t.Fatalf("expected resume to reacquire slot and start tick, state=%v cmd=%v active=%d capErr=%v",
			m.Engine.State, resumeCmd != nil, lim.Active(), m.CapacityErr)
	}

	// 7. Duplicate tick prevention: only current tickSeq advances simulation.
	currentSeq := m.tickSeq
	m, dupCmd := m.Update(tickMsg{seq: currentSeq - 1})
	if dupCmd != nil {
		t.Fatal("expected duplicate/stale tick to be rejected")
	}
	m, nextCmd := m.Update(tickMsg{seq: currentSeq})
	if nextCmd == nil || m.tickSeq != currentSeq+1 {
		t.Fatalf("expected valid tick to advance seq from %d to %d, got %d", currentSeq, currentSeq+1, m.tickSeq)
	}
}

func TestArcadePauseRestartExitLifecycle(t *testing.T) {
	lim := NewLimiter(1)
	guard := NewSessionGuard(lim)
	m := NewModel(7, 80, 24, DefaultFPS)
	m.Guard = guard

	// Launch.
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Engine.State != StatePlaying || cmd == nil || lim.Active() != 1 {
		t.Fatalf("launch failed: state=%v cmd=%v active=%d", m.Engine.State, cmd != nil, lim.Active())
	}

	// Pause and resume.
	pausedSeq := m.tickSeq
	m, pCmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.Engine.State != StatePaused || pCmd != nil || m.tickSeq == pausedSeq {
		t.Fatalf("pause failed: state=%v cmd=%v", m.Engine.State, pCmd != nil)
	}
	m, rCmd := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.Engine.State != StatePlaying || rCmd == nil {
		t.Fatalf("resume failed: state=%v cmd=%v", m.Engine.State, rCmd != nil)
	}

	// Game over -> restart.
	m.Engine.State = StateGameOver
	m.Engine.Score = 900
	m, rstCmd := m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if m.Engine.State != StatePlaying || m.Engine.Score != 0 || rstCmd == nil {
		t.Fatalf("restart from game over failed: state=%v score=%d cmd=%v", m.Engine.State, m.Engine.Score, rstCmd != nil)
	}

	// Repeated resizing while playing.
	for _, sz := range [][2]int{{120, 40}, {34, 15}, {80, 24}, {20, 10}, {100, 30}} {
		_ = m.Resize(sz[0], sz[1])
	}
	if m.Engine.State != StatePaused || lim.Active() != 0 {
		t.Fatalf("expected paused with released slot after passing through 20x10, state=%v active=%d", m.Engine.State, lim.Active())
	}

	// Esc emits ExitMsg and releases guard.
	m, exitCmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if exitCmd == nil || exitCmd() != (ExitMsg{}) || lim.Active() != 0 {
		t.Fatalf("expected ExitMsg and active=0, active=%d", lim.Active())
	}
}
