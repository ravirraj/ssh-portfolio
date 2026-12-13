package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ravirraj/tui-portfolio/internal/assistant"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

type assistantTurn struct {
	question  string
	answer    string
	pending   string
	citations []assistant.Citation
	followUps []string
	completed bool
	errText   string
}

type assistantState struct {
	client     *assistant.Client
	sessionID  string
	sessionCtx context.Context
	turns      []assistantTurn
	input      cmdLine
	streaming  bool
	reqSeq     uint64
	cancel     context.CancelFunc
	streamCh   <-chan tea.Msg
}

type assistantEventMsg struct {
	reqID uint64
	event assistant.StreamEvent
}

type assistantDoneMsg struct {
	reqID uint64
	err   error
}

func waitForAssistantMsg(ch <-chan tea.Msg) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

func (a *assistantState) completedHistory() []assistant.ChatTurn {
	var hist []assistant.ChatTurn
	for _, t := range a.turns {
		if !t.completed || t.errText != "" || strings.TrimSpace(t.answer) == "" {
			continue
		}
		hist = append(hist,
			assistant.ChatTurn{Role: "user", Content: t.question},
			assistant.ChatTurn{Role: "assistant", Content: t.answer},
		)
	}
	if len(hist) > assistant.MaxHistoryTurns {
		hist = hist[len(hist)-assistant.MaxHistoryTurns:]
	}
	return hist
}

func (a *assistantState) cancelActive() {
	a.reqSeq++
	a.streaming = false
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.streamCh = nil
}

func (a *assistantState) clearConversation() {
	a.cancelActive()
	a.turns = nil
	a.input.reset()
}

func (a *assistantState) startRequest(question string) tea.Cmd {
	a.cancelActive()

	hist := a.completedHistory()
	a.turns = append(a.turns, assistantTurn{question: question})
	if len(a.turns) > assistant.MaxTranscriptTurns {
		a.turns = a.turns[len(a.turns)-assistant.MaxTranscriptTurns:]
	}

	parentCtx := a.sessionCtx
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	reqCtx, cancel := context.WithCancel(parentCtx)
	reqID := a.reqSeq
	a.cancel = cancel
	a.streaming = true

	ch := make(chan tea.Msg, 32)
	a.streamCh = ch

	client := a.client
	sessionID := a.sessionID

	go func() {
		defer close(ch)
		err := client.StreamChat(reqCtx, sessionID, question, hist, func(ev assistant.StreamEvent) error {
			select {
			case ch <- assistantEventMsg{reqID: reqID, event: ev}:
				return nil
			case <-reqCtx.Done():
				return reqCtx.Err()
			}
		})
		select {
		case ch <- assistantDoneMsg{reqID: reqID, err: err}:
		case <-reqCtx.Done():
			// Still notify TUI if stream was cancelled locally.
			select {
			case ch <- assistantDoneMsg{reqID: reqID, err: err}:
			default:
			}
		}
	}()

	return waitForAssistantMsg(ch)
}

func (a *assistantState) applyEvent(msg assistantEventMsg) bool {
	if msg.reqID != a.reqSeq || len(a.turns) == 0 {
		return false
	}
	turn := &a.turns[len(a.turns)-1]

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
		cites := msg.event.Sources
		if len(cites) > assistant.MaxCitations {
			cites = cites[:assistant.MaxCitations]
		}
		turn.citations = cites
		if len(msg.event.SuggestedFollowUps) > 0 {
			fups := msg.event.SuggestedFollowUps
			if len(fups) > assistant.MaxFollowUps {
				fups = fups[:assistant.MaxFollowUps]
			}
			turn.followUps = fups
		}
	case "done":
		if len(msg.event.SuggestedFollowUps) > 0 {
			fups := msg.event.SuggestedFollowUps
			if len(fups) > assistant.MaxFollowUps {
				fups = fups[:assistant.MaxFollowUps]
			}
			turn.followUps = fups
		}
	}
	return true
}

func (a *assistantState) applyDone(msg assistantDoneMsg) bool {
	if msg.reqID != a.reqSeq {
		return false
	}
	a.streaming = false
	a.cancel = nil
	a.streamCh = nil

	if len(a.turns) > 0 {
		turn := &a.turns[len(a.turns)-1]
		turn.pending = ""
		if msg.err == nil {
			turn.completed = true
		} else {
			turn.completed = false
			turn.errText = ui.SanitizeText(msg.err.Error())
		}
	}
	return true
}

func (m *Model) handleAssistantEvent(msg assistantEventMsg) tea.Cmd {
	wasBottom := m.isAtBottom(SectionAskAI)
	applied := m.assistant.applyEvent(msg)

	// Coalesce any already-buffered events in streamCh to avoid per-token renders.
	for m.assistant.streamCh != nil {
		select {
		case nextMsg, ok := <-m.assistant.streamCh:
			if !ok {
				m.assistant.streamCh = nil
			} else if ev, isEv := nextMsg.(assistantEventMsg); isEv {
				if m.assistant.applyEvent(ev) {
					applied = true
				}
				continue
			} else if done, isDone := nextMsg.(assistantDoneMsg); isDone {
				m.handleAssistantDone(done)
				return nil
			}
		default:
			if applied && wasBottom && m.activeSection == SectionAskAI {
				m.scrollToBottom(SectionAskAI)
			}
			return waitForAssistantMsg(m.assistant.streamCh)
		}
	}
	if applied && wasBottom && m.activeSection == SectionAskAI {
		m.scrollToBottom(SectionAskAI)
	}
	return nil
}

func (m *Model) handleAssistantDone(msg assistantDoneMsg) {
	wasBottom := m.isAtBottom(SectionAskAI)
	if m.assistant.applyDone(msg) && wasBottom && m.activeSection == SectionAskAI {
		m.scrollToBottom(SectionAskAI)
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
		m.scrollOffsets[SectionAskAI] = 0
		return m, nil
	case "up":
		if m.scrollOffsets[SectionAskAI] > 0 {
			m.scrollOffsets[SectionAskAI]--
		}
		return m, nil
	case "down":
		m.scrollOffsets[SectionAskAI]++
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
		m.scrollToBottom(SectionAskAI)
		return m, cmd
	}

	applyLineEditKey(&m.assistant.input, msg)
	return m, nil
}
