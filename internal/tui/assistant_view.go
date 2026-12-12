package tui

import (
	"context"
	"fmt"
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

func (m *Model) renderAssistant(width int) []string {
	if width <= 0 {
		return nil
	}
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	if m.assistant.client == nil {
		lines = append(lines, ui.Truncate(m.theme.SectionTitle.Render("Ask AI is currently disabled."), width))
		lines = append(lines, "")
		for _, wl := range ui.Wrap("This SSH portfolio is running in offline static mode. All six portfolio sections remain fully available.", width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
		return lines
	}

	if len(m.assistant.turns) == 0 {
		lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render("Ask about Raviraj's engineering work."), width))
		lines = append(lines, "")
		for _, wl := range ui.Wrap("Grounded Q&A backed by Raviraj's portfolio, projects (EchoID, InkRush, Terminal Chat, Anatomy), and open-source PRs.", width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
		lines = append(lines, "")
		lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("EXAMPLE QUESTIONS"), width))
		for _, ex := range []string{
			"• How does EchoID fingerprint audio?",
			"• What did Raviraj build in answerLoops PR #745?",
			"• How does Terminal Chat encrypt messages?",
		} {
			for _, wl := range ui.Wrap(ex, width) {
				lines = append(lines, m.theme.SecondaryText.Render(wl))
			}
		}
		lines = append(lines, "")
		if m.focus == FocusNav {
			lines = append(lines, ui.Truncate(m.theme.MutedText.Render("Press Tab or Enter to type a question."), width))
		} else {
			lines = append(lines, ui.Truncate(m.theme.MutedText.Render("Type your question below and press Enter."), width))
		}
		return lines
	}

	for ti, turn := range m.assistant.turns {
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("YOU"), width))
		for _, wl := range ui.Wrap(turn.question, width) {
			lines = append(lines, m.theme.Body.Render(wl))
		}
		lines = append(lines, "")

		statusLabel := "ASSISTANT"
		if m.assistant.streaming && ti == len(m.assistant.turns)-1 {
			statusLabel = "ASSISTANT · streaming…"
		}
		lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(statusLabel), width))

		if turn.answer != "" {
			lines = append(lines, m.formatAssistantMarkdown(turn.answer, width)...)
		} else if m.assistant.streaming && ti == len(m.assistant.turns)-1 {
			lines = append(lines, m.theme.MutedText.Render("Thinking…"))
		}

		if len(turn.citations) > 0 {
			lines = append(lines, "")
			lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("SOURCES"), width))
			for ci, c := range turn.citations {
				title := ui.SanitizeText(c.Title)
				if title == "" {
					title = "Source"
				}
				if ui.ValidPublicURL(c.URL) {
					link := ui.Hyperlink(c.URL, title)
					entry := fmt.Sprintf("[%d] %s — %s", ci+1, link, c.URL)
					for _, wl := range ui.Wrap(entry, width) {
						lines = append(lines, m.theme.SecondaryText.Render(wl))
					}
				} else {
					for _, wl := range ui.Wrap(fmt.Sprintf("[%d] %s", ci+1, title), width) {
						lines = append(lines, m.theme.SecondaryText.Render(wl))
					}
				}
			}
		}

		if len(turn.followUps) > 0 {
			lines = append(lines, "")
			lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("FOLLOW-UPS"), width))
			for _, f := range turn.followUps {
				for _, wl := range ui.Wrap("• "+ui.SanitizeText(f), width) {
					lines = append(lines, m.theme.MutedText.Render(wl))
				}
			}
		}

		if turn.errText != "" {
			lines = append(lines, "")
			for _, wl := range ui.Wrap("Note: "+turn.errText, width) {
				lines = append(lines, m.theme.MutedText.Render(wl))
			}
		}

		if ti < len(m.assistant.turns)-1 {
			lines = append(lines, "")
			lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
			lines = append(lines, "")
		}
	}

	return lines
}

func (m Model) formatAssistantMarkdown(raw string, width int) []string {
	var out []string
	inCode := false
	rawLines := strings.Split(raw, "\n")

	for _, rl := range rawLines {
		trimmed := strings.TrimSpace(rl)
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			for _, wl := range ui.Wrap(rl, ui.Clamp(width-2, 8, width)) {
				out = append(out, "  "+m.theme.MutedText.Render(wl))
			}
			continue
		}
		if trimmed == "" {
			out = append(out, "")
			continue
		}
		if strings.HasPrefix(trimmed, "### ") || strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "# ") {
			heading := strings.TrimLeft(trimmed, "# ")
			out = append(out, ui.Truncate(m.theme.SectionTitle.Render(strings.ReplaceAll(heading, "`", "")), width))
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			body := strings.ReplaceAll(trimmed[2:], "`", "")
			wrapped := ui.Wrap(body, ui.Clamp(width-2, 8, width))
			for idx, wl := range wrapped {
				prefix := "  "
				if idx == 0 {
					prefix = "• "
				}
				out = append(out, m.theme.SecondaryText.Render(prefix+wl))
			}
			continue
		}
		clean := strings.ReplaceAll(rl, "`", "")
		for _, wl := range ui.Wrap(clean, width) {
			out = append(out, m.theme.SecondaryText.Render(wl))
		}
	}
	return out
}
