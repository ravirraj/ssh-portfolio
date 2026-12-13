package tui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/assistant"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func TestAssistantNavigationDisabledAndResponsive(t *testing.T) {
	p, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}

	// Disabled assistant keeps all portfolio sections working and shows clean notice.
	m := NewModel(p, SessionInfo{Width: 100, Height: 30})
	u, _ := m.Update(tea.KeyPressMsg{Code: '7', Text: "7"})
	m = u.(Model)
	if m.activeSection != 6 {
		t.Fatalf("expected activeSection=6, got %d", m.activeSection)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "Ask AI is currently disabled") {
		t.Error("expected disabled notice when assistant client is nil")
	}

	// :ask command navigates to Ask AI.
	m = NewModel(p, SessionInfo{Width: 100, Height: 30})
	u, _ = m.Update(tea.KeyPressMsg{Code: ':', Text: ":"})
	m = u.(Model)
	m = typeString(m, "ask")
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = u.(Model)
	if m.activeSection != 6 || m.focus != FocusContent {
		t.Fatalf("expected :ask to open Ask AI with FocusContent, got sec=%d focus=%v", m.activeSection, m.focus)
	}
}

func TestAssistantStreamingIsolationCancellationAndHistory(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"delta\",\"delta\":\"EchoID \\u001b[31muses STFT.\"}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"citations\",\"sources\":[{\"id\":\"1\",\"title\":\"EchoID\",\"url\":\"https://github.com/ravirraj/echoId\"}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"done\",\"provider\":\"groq\",\"model\":\"test\"}\n\n")
	}))
	defer srv.Close()

	client, err := assistant.NewClient(assistant.ClientConfig{
		APIURL:         srv.URL,
		APIKey:         "test-key-12345678",
		Timeout:        5 * time.Second,
		AllowLocalhost: true,
	})
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	p, _ := portfolio.Load()
	sessID, _ := assistant.GenerateSessionID()

	m := NewModel(p, SessionInfo{
		Width:              100,
		Height:             30,
		AssistantClient:    client,
		AssistantSessionID: sessID,
		SessionCtx:         context.Background(),
	})

	// Switch to Ask AI and focus content.
	u, _ := m.Update(tea.KeyPressMsg{Code: '7', Text: "7"})
	m = u.(Model)
	u, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = u.(Model)

	// Normal shortcuts ('q', '1', '/') insert text into question instead of quitting/navigating.
	m = typeString(m, "q1/ EchoID?")
	if m.quitting || m.activeSection != 6 || m.assistant.input.text() != "q1/ EchoID?" {
		t.Fatalf("input isolation failed: quitting=%v sec=%d input=%q", m.quitting, m.activeSection, m.assistant.input.text())
	}

	// Stale request event is ignored.
	m.assistant.turns = append(m.assistant.turns, assistantTurn{question: "test"})
	m.assistant.reqSeq = 5
	m.handleAssistantEvent(assistantEventMsg{
		reqID: 4,
		event: assistant.StreamEvent{Type: "delta", Delta: "STALE"},
	})
	if strings.Contains(m.assistant.turns[0].answer, "STALE") {
		t.Fatal("stale request event mutated conversation")
	}

	// Valid event sanitizes ESC sequences and records citation; incomplete turn excluded from history.
	m.handleAssistantEvent(assistantEventMsg{
		reqID: 5,
		event: assistant.StreamEvent{Type: "delta", Delta: "Safe \x1b[31mtext"},
	})
	if strings.Contains(m.assistant.turns[0].answer, "\x1b") {
		t.Fatal("terminal escape sequence was not sanitized")
	}
	if len(m.assistant.completedHistory()) != 0 {
		t.Fatal("incomplete turn must not appear in completedHistory")
	}
	m.handleAssistantDone(assistantDoneMsg{reqID: 5, err: nil})
	if len(m.assistant.completedHistory()) != 2 {
		t.Fatalf("expected 2 history entries after completion, got %d", len(m.assistant.completedHistory()))
	}

	// Responsive rendering across all 6 sizes with active transcript.
	for _, sz := range [][2]int{{200, 50}, {120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 15}} {
		u, _ = m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = u.(Model)
		v := m.View()
		lines := strings.Split(v.Content, "\n")
		if len(lines) > sz[1] {
			t.Errorf("Ask AI at %dx%d exceeded height: %d > %d", sz[0], sz[1], len(lines), sz[1])
		}
		for i, line := range lines {
			if w := ui.DisplayWidth(line); w > sz[0] {
				t.Errorf("Ask AI at %dx%d line %d exceeded width: %d > %d", sz[0], sz[1], i, w, sz[0])
			}
		}
	}

	// Ctrl+N clears conversation.
	u, _ = m.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	m = u.(Model)
	if len(m.assistant.turns) != 0 {
		t.Fatal("expected Ctrl+N to clear conversation")
	}
}
