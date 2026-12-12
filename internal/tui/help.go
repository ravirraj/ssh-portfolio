package tui

import "github.com/ravirraj/tui-portfolio/internal/ui"

type helpGroup struct {
	Title string
	Items []ui.KeyHint
}

func (m Model) renderHelp(width int) []string {
	if width <= 0 {
		return nil
	}

	groups := []helpGroup{
		{
			Title: "NAVIGATION",
			Items: []ui.KeyHint{
				{Key: "1 – 7", Desc: "Switch section directly"},
				{Key: "Tab / Shift+Tab", Desc: "Switch focus between index and content"},
				{Key: "↑/↓ or j/k", Desc: "Move selection or scroll"},
				{Key: "Enter", Desc: "Open section, project, or PR detail"},
				{Key: "Esc", Desc: "Collapse detail or return to index"},
			},
		},
		{
			Title: "CONTENT & AI",
			Items: []ui.KeyHint{
				{Key: "Home / End", Desc: "Jump to top or bottom"},
				{Key: "PgUp / PgDn", Desc: "Scroll by viewport page"},
				{Key: "Ctrl+N / Ctrl+X", Desc: "New Ask AI chat / Cancel active response"},
			},
		},
		{
			Title: "TOOLS",
			Items: []ui.KeyHint{
				{Key: "/ or Ctrl+K", Desc: "Search sections, projects, stack, and PRs"},
				{Key: ":", Desc: "Open Neovim-style command line"},
				{Key: "?", Desc: "Toggle this keyboard shortcuts reference"},
			},
		},
		{
			Title: "SESSION",
			Items: []ui.KeyHint{
				{Key: "q or Ctrl+C", Desc: "Disconnect cleanly"},
			},
		},
	}

	lines := []string{
		ui.RenderSectionHeading(m.theme, "?", "KEYBOARD SHORTCUTS", width),
		"",
	}

	keyCol := 18
	if width < 52 {
		keyCol = 14
	}

	for gi, g := range groups {
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render(g.Title), width))
		for _, item := range g.Items {
			if width < 40 {
				lines = append(lines, ui.Truncate(m.theme.FooterKey.Render(item.Key)+" "+m.theme.SecondaryText.Render(item.Desc), width))
				continue
			}
			left := ui.PadRight(m.theme.FooterKey.Render(item.Key), keyCol)
			descAvail := ui.Clamp(width-keyCol, 10, width)
			wrapped := ui.Wrap(item.Desc, descAvail)
			for wi, wl := range wrapped {
				if wi == 0 {
					lines = append(lines, left+m.theme.SecondaryText.Render(wl))
				} else {
					lines = append(lines, ui.PadRight("", keyCol)+m.theme.SecondaryText.Render(wl))
				}
			}
		}
		if gi < len(groups)-1 {
			lines = append(lines, "")
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render("Not everything in this terminal is down to earth."), width))

	return lines
}
