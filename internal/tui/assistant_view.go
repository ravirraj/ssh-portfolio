package tui

import (
	"fmt"
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/ui"
)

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
					prefix := fmt.Sprintf("[%d] ", ci+1)
					titleAvail := ui.Clamp(width-len(prefix), 8, width)
					link := ui.Hyperlink(c.URL, ui.Truncate(title, titleAvail))
					lines = append(lines, m.theme.Body.Render(prefix)+m.theme.SecondaryText.Render(link))
					if c.URL != title {
						urlAvail := ui.Clamp(width-4, 8, width)
						for _, wl := range ui.Wrap(c.URL, urlAvail) {
							lines = append(lines, "    "+m.theme.MutedText.Render(wl))
						}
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
			const errPrefix = "Error: "
			for idx, wl := range ui.Wrap(errPrefix+turn.errText, width) {
				if idx == 0 && strings.HasPrefix(wl, errPrefix) {
					rest := strings.TrimPrefix(wl, errPrefix)
					lines = append(lines, m.theme.AccentLabel.Render(errPrefix)+m.theme.SecondaryText.Render(rest))
				} else {
					lines = append(lines, m.theme.SecondaryText.Render(wl))
				}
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
