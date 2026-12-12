package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
)

func TestModelViewAndCtrlCQuit(t *testing.T) {
	data, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load() failed: %v", err)
	}

	m := NewModel(data, SessionInfo{
		SessionID:  "sess-1",
		RemoteAddr: "127.0.0.1:50000",
		Width:      80,
		Height:     24,
	})

	view := m.View()
	if !view.AltScreen {
		t.Error("expected AltScreen to be true")
	}
	if !strings.Contains(view.Content, data.Overview.Name) {
		t.Errorf("view missing portfolio name %q: %s", data.Overview.Name, view.Content)
	}
	if !strings.Contains(view.Content, "sess-1") {
		t.Errorf("view missing session id: %s", view.Content)
	}

	// Independent resize does not affect another model.
	m2 := NewModel(data, SessionInfo{SessionID: "sess-2", Width: 100, Height: 30})
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if cmd != nil {
		t.Fatalf("unexpected cmd on WindowSizeMsg: %v", cmd)
	}
	mUpdated := updated.(Model)
	if mUpdated.width != 120 || m2.width != 100 {
		t.Fatalf("session state leaked between models: m=%d m2=%d", mUpdated.width, m2.width)
	}

	// Ctrl+C triggers tea.Quit.
	_, quitCmd := mUpdated.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if quitCmd == nil {
		t.Fatal("expected non-nil quit command on ctrl+c")
	}
	if msg := quitCmd(); msg != (tea.QuitMsg{}) {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}
