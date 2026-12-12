package tui

import (
	"fmt"
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/ui"
)

const maxCmdLineRunes = 64

type cmdLine struct {
	runes          []rune
	cursor         int
	selected       int
	scroll         int
	maxRunes       int
	selectionMoved bool
	errMsg         string
}

func (c cmdLine) limit() int {
	if c.maxRunes > 0 {
		return c.maxRunes
	}
	return maxCmdLineRunes
}

func (c *cmdLine) reset() {
	c.runes = nil
	c.cursor = 0
	c.selected = 0
	c.scroll = 0
	c.selectionMoved = false
	c.errMsg = ""
}

func (c cmdLine) text() string {
	return string(c.runes)
}

func (c *cmdLine) setText(s string) {
	clean := ui.SanitizeText(s)
	r := []rune(clean)
	if lim := c.limit(); len(r) > lim {
		r = r[:lim]
	}
	c.runes = r
	c.cursor = len(r)
	c.selected = 0
	c.scroll = 0
	c.selectionMoved = false
	c.errMsg = ""
}

func (c *cmdLine) insert(s string) {
	clean := ui.SanitizeText(s)
	if clean == "" {
		return
	}
	add := []rune(clean)
	avail := c.limit() - len(c.runes)
	if avail <= 0 {
		return
	}
	if len(add) > avail {
		add = add[:avail]
	}

	next := make([]rune, 0, len(c.runes)+len(add))
	next = append(next, c.runes[:c.cursor]...)
	next = append(next, add...)
	next = append(next, c.runes[c.cursor:]...)
	c.runes = next
	c.cursor += len(add)
	c.selected = 0
	c.scroll = 0
	c.selectionMoved = false
	c.errMsg = ""
}

func (c *cmdLine) backspace() {
	if c.cursor <= 0 || len(c.runes) == 0 {
		return
	}
	c.runes = append(c.runes[:c.cursor-1], c.runes[c.cursor:]...)
	c.cursor--
	c.selected = 0
	c.scroll = 0
	c.selectionMoved = false
	c.errMsg = ""
}

func (c *cmdLine) deleteChar() {
	if c.cursor >= len(c.runes) {
		return
	}
	c.runes = append(c.runes[:c.cursor], c.runes[c.cursor+1:]...)
	c.selected = 0
	c.scroll = 0
	c.selectionMoved = false
	c.errMsg = ""
}

func (c *cmdLine) moveLeft() {
	if c.cursor > 0 {
		c.cursor--
	}
}

func (c *cmdLine) moveRight() {
	if c.cursor < len(c.runes) {
		c.cursor++
	}
}

func (c *cmdLine) home() {
	c.cursor = 0
}

func (c *cmdLine) end() {
	c.cursor = len(c.runes)
}

func (c *cmdLine) moveSelection(delta, total, maxVisible int) {
	if total <= 0 {
		c.selected = 0
		c.scroll = 0
		return
	}
	c.selected = ui.Clamp(c.selected+delta, 0, total-1)
	c.selectionMoved = true
	if maxVisible > 0 {
		if c.selected < c.scroll {
			c.scroll = c.selected
		} else if c.selected >= c.scroll+maxVisible {
			c.scroll = c.selected - maxVisible + 1
		}
	}
}

func (c cmdLine) renderInputLine(t ui.Theme, prefix string, width int, rightMeta string) string {
	if width <= 0 {
		return ""
	}

	metaStr := ""
	if c.errMsg != "" {
		metaStr = t.RowFocused.Render(" " + c.errMsg + " ")
	} else if rightMeta != "" {
		metaStr = t.MutedText.Render(rightMeta)
	}

	mw := ui.DisplayWidth(metaStr)
	pw := ui.DisplayWidth(prefix)
	inputBudget := width - pw
	if metaStr != "" && mw+pw+6 <= width {
		inputBudget = width - pw - mw - 2
	} else {
		metaStr = ""
		mw = 0
	}
	if inputBudget < 4 {
		inputBudget = max(1, width-pw)
	}

	// Horizontal scroll window keeping cursor visible inside inputBudget.
	winStart := 0
	if c.cursor >= inputBudget {
		winStart = c.cursor - inputBudget + 1
	}
	winEnd := min(len(c.runes), winStart+inputBudget)
	curPos := c.cursor - winStart
	visible := c.runes[winStart:winEnd]

	before := string(visible[:min(curPos, len(visible))])
	atCursor := " "
	after := ""
	if curPos < len(visible) {
		atCursor = string(visible[curPos : curPos+1])
		after = string(visible[curPos+1:])
	}

	left := t.AccentLabel.Render(prefix) + t.Body.Render(before) + t.NavFocused.Render(atCursor) + t.Body.Render(after)
	if metaStr != "" {
		lw := ui.DisplayWidth(left)
		if lw+2+mw <= width {
			return ui.PadRight(left+strings.Repeat(" ", width-lw-mw)+metaStr, width)
		}
	}

	return ui.PadRight(left, width)
}

func (c cmdLine) renderSearchSuggestions(t ui.Theme, results []SearchResult, width, maxRows int) []string {
	if width <= 0 || maxRows <= 0 {
		return nil
	}

	if len(results) == 0 {
		if strings.TrimSpace(c.text()) == "" {
			return nil
		}
		return []string{ui.PadRight(t.MutedText.Render("  No matching portfolio items"), width)}
	}

	var lines []string
	// Header row when enough room (>= 3 rows)
	itemSlots := maxRows
	if maxRows >= 3 {
		headerLabel := "SEARCH"
		if strings.TrimSpace(c.text()) == "" {
			headerLabel = "SUGGESTIONS"
		}
		countStr := fmt.Sprintf("%d matches", len(results))
		if len(results) == 1 {
			countStr = "1 match"
		}
		left := t.Eyebrow.Render("  " + headerLabel)
		right := t.MutedText.Render(countStr)
		gap := width - ui.DisplayWidth(left) - ui.DisplayWidth(right)
		if gap >= 2 {
			lines = append(lines, ui.PadRight(left+strings.Repeat(" ", gap)+right, width))
		} else {
			lines = append(lines, ui.PadRight(left, width))
		}
		itemSlots--
	}

	start := ui.Clamp(c.scroll, 0, max(0, len(results)-itemSlots))
	end := min(len(results), start+itemSlots)

	for i := start; i < end; i++ {
		res := results[i]
		selected := i == c.selected
		meta := res.Entry.Category
		if width < 48 {
			meta = ""
		}
		lines = append(lines, ui.RenderSelectedRow(t, res.Entry.Title, meta, selected, true, width)...)
	}

	return lines
}

func (c cmdLine) renderCommandSuggestions(t ui.Theme, cmds []Command, width, maxRows int) []string {
	if width <= 0 || maxRows <= 0 {
		return nil
	}
	if len(cmds) == 0 {
		return []string{ui.PadRight(t.MutedText.Render("  No matching command"), width)}
	}

	start := ui.Clamp(c.scroll, 0, max(0, len(cmds)-maxRows))
	end := min(len(cmds), start+maxRows)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		cmd := cmds[i]
		selected := i == c.selected
		nameCol := ui.PadRight(cmd.Name, 12)
		rowText := nameCol + "  " + cmd.Description
		if width < 48 {
			rowText = cmd.Name
		}
		prefix := "  "
		if selected {
			prefix = "▸ "
		}
		full := prefix + rowText
		if selected {
			lines = append(lines, t.RowFocused.Render(ui.PadRight(full, width)))
		} else {
			namePart := t.Body.Render("  " + nameCol)
			descPart := ""
			if width >= 48 {
				descPart = "  " + t.MutedText.Render(cmd.Description)
			}
			lines = append(lines, ui.PadRight(namePart+descPart, width))
		}
	}
	return lines
}
