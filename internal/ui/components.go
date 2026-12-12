package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// NavSection represents a top-level portfolio section in the navigation rail.
type NavSection struct {
	Number string
	Label  string
}

// MetricItem represents a single metric value + label pair.
type MetricItem struct {
	Value string
	Label string
}

// KeyHint represents a keyboard shortcut and its action label for the footer.
type KeyHint struct {
	Key  string
	Desc string
}

// RenderSeparator draws a thin horizontal rule of exact cell width.
func RenderSeparator(t Theme, width int) string {
	if width <= 0 {
		return ""
	}
	return t.Separator.Render(strings.Repeat("─", width))
}

// RenderHeader renders the top brand bar and connection status.
func RenderHeader(t Theme, width int, brand, subtitle, status string, compact bool) string {
	if width <= 0 {
		return ""
	}

	left := t.HeaderBrand.Render(brand)
	right := t.HeaderStatus.Render(status)
	leftW := DisplayWidth(left)
	rightW := DisplayWidth(right)

	var line1 string
	if leftW+rightW+2 <= width {
		gap := width - leftW - rightW
		line1 = left + strings.Repeat(" ", gap) + right
	} else {
		line1 = PadRight(left, width)
	}

	if compact || subtitle == "" {
		return PadRight(line1, width)
	}

	line2 := PadRight(t.HeaderSub.Render(subtitle), width)
	return PadRight(line1, width) + "\n" + line2
}

// RenderNav renders the persistent vertical INDEX navigation pane.
func RenderNav(t Theme, sections []NavSection, activeIdx int, focused bool, width int) []string {
	if width <= 0 {
		return nil
	}

	lines := make([]string, 0, len(sections)+3)
	heading := t.NavHeading.Render("INDEX")
	if focused {
		heading = t.NavHeading.Render("INDEX ") + t.HeaderStatus.Render("●")
	}
	lines = append(lines, PadRight(heading, width))
	lines = append(lines, strings.Repeat(" ", width))

	for i, sec := range sections {
		marker := "  "
		if i == activeIdx {
			marker = "▸ "
		}
		raw := fmt.Sprintf(" %s%s %s ", marker, sec.Number, sec.Label)
		padded := PadRight(raw, width)

		var rendered string
		switch {
		case i == activeIdx && focused:
			rendered = t.NavFocused.Render(padded)
		case i == activeIdx:
			rendered = t.NavSelected.Render(padded)
		default:
			numPart := t.NavNum.Render("   " + sec.Number + " ")
			lblPart := t.NavItem.Render(sec.Label)
			rendered = PadRight(numPart+lblPart, width)
		}
		lines = append(lines, rendered)
	}

	return lines
}

// RenderCompactNav renders a horizontal section bar for narrow single-pane terminals.
func RenderCompactNav(t Theme, sections []NavSection, activeIdx int, focused bool, width int) string {
	if width <= 0 {
		return ""
	}

	var parts []string
	for i, sec := range sections {
		label := fmt.Sprintf("%s %s", sec.Number, sec.Label)
		switch {
		case i == activeIdx && focused:
			parts = append(parts, t.CompactActive.Render(" "+label+" "))
		case i == activeIdx:
			parts = append(parts, t.NavSelected.Render(" ▸ "+label+" "))
		default:
			parts = append(parts, t.CompactNav.Render(label))
		}
	}

	var rows []string
	cur := ""
	for _, p := range parts {
		sep := "  "
		if cur == "" {
			if DisplayWidth(p) > width {
				rows = append(rows, PadRight(p, width))
			} else {
				cur = p
			}
			continue
		}
		if DisplayWidth(cur)+DisplayWidth(sep)+DisplayWidth(p) <= width {
			cur += sep + p
		} else {
			rows = append(rows, PadRight(cur, width))
			cur = Truncate(p, width)
		}
	}
	if cur != "" {
		rows = append(rows, PadRight(cur, width))
	}
	return strings.Join(rows, "\n")
}

// RenderSectionHeading renders the section eyebrow heading (e.g. "01 / OVERVIEW").
func RenderSectionHeading(t Theme, num, title string, width int) string {
	text := fmt.Sprintf("%s / %s", num, strings.ToUpper(title))
	return Truncate(t.Eyebrow.Render(text), width)
}

// RenderSelectedRow renders a selectable list row with distinct focused vs unfocused state.
func RenderSelectedRow(t Theme, title, meta string, selected, focused bool, width int) []string {
	if width <= 0 {
		return nil
	}

	prefix := "  "
	if selected {
		prefix = "▸ "
	}

	lineText := prefix + title
	if meta != "" && DisplayWidth(lineText)+3+DisplayWidth(meta) <= width {
		gap := width - DisplayWidth(lineText) - DisplayWidth(meta)
		lineText += strings.Repeat(" ", gap) + meta
	}

	var styled string
	switch {
	case selected && focused:
		styled = t.RowFocused.Render(PadRight(lineText, width))
	case selected:
		styled = t.RowSelected.Render(PadRight(lineText, width))
	default:
		if meta != "" && DisplayWidth(prefix+title)+3+DisplayWidth(meta) <= width {
			gap := width - DisplayWidth(prefix+title) - DisplayWidth(meta)
			styled = t.RowTitle.Render(prefix+title) + strings.Repeat(" ", gap) + t.MutedText.Render(meta)
		} else {
			styled = Truncate(t.RowTitle.Render(prefix+title), width)
		}
	}
	return []string{styled}
}

// RenderMetricPair renders metrics cleanly side-by-side when space permits, or stacked on narrow screens.
func RenderMetricPair(t Theme, metrics []MetricItem, width int) []string {
	if len(metrics) == 0 || width <= 0 {
		return nil
	}

	// Stack vertically if narrow.
	if width < 38 || len(metrics) == 1 {
		var out []string
		for _, m := range metrics {
			out = append(out, Truncate(t.MetricValue.Render(m.Value)+"  "+t.MetricLabel.Render(m.Label), width))
		}
		return out
	}

	colWidth := width / len(metrics)
	if colWidth < 16 {
		var out []string
		for _, m := range metrics {
			out = append(out, Truncate(t.MetricValue.Render(m.Value)+"  "+t.MetricLabel.Render(m.Label), width))
		}
		return out
	}

	valRow := ""
	lblRow := ""
	for i, m := range metrics {
		val := t.MetricValue.Render(m.Value)
		lbl := t.MetricLabel.Render(m.Label)
		if i < len(metrics)-1 && colWidth > 4 {
			val = Truncate(val, colWidth-2)
			lbl = Truncate(lbl, colWidth-2)
		}
		valRow += PadRight(val, colWidth)
		lblRow += PadRight(lbl, colWidth)
	}
	return []string{
		Truncate(strings.TrimRight(valRow, " "), width),
		Truncate(strings.TrimRight(lblRow, " "), width),
	}
}

// RenderTechLabels renders wrapped inline technology tags without overflowing width.
func RenderTechLabels(t Theme, items []string, width int) []string {
	if len(items) == 0 || width <= 0 {
		return nil
	}

	var rows []string
	cur := ""
	for _, item := range items {
		tag := t.TechLabel.Render(item)
		if DisplayWidth(tag) > width {
			tag = Truncate(t.MutedText.Render(item), width)
		}
		if cur == "" {
			cur = tag
			continue
		}
		if DisplayWidth(cur)+1+DisplayWidth(tag) <= width {
			cur += " " + tag
		} else {
			rows = append(rows, cur)
			cur = tag
		}
	}
	if cur != "" {
		rows = append(rows, cur)
	}
	return rows
}

// RenderViewport slices content lines by scrollOffset for the given height and pads/truncates to width.
func RenderViewport(lines []string, scrollOffset, height, width int) ([]string, int) {
	if height <= 0 || width <= 0 {
		return nil, 0
	}

	maxOffset := len(lines) - height
	if maxOffset < 0 {
		maxOffset = 0
	}
	offset := Clamp(scrollOffset, 0, maxOffset)

	end := offset + height
	if end > len(lines) {
		end = len(lines)
	}

	out := make([]string, 0, height)
	for i := offset; i < end; i++ {
		out = append(out, PadRight(lines[i], width))
	}
	for len(out) < height {
		out = append(out, strings.Repeat(" ", width))
	}
	return out, offset
}

// RenderFooter renders contextual keyboard hints and optional scroll position indicator.
func RenderFooter(t Theme, hints []KeyHint, width int, scrollInfo string) string {
	if width <= 0 {
		return ""
	}

	var renderedHints []string
	for _, h := range hints {
		renderedHints = append(renderedHints, t.FooterKey.Render(h.Key)+" "+t.FooterDesc.Render(h.Desc))
	}

	left := ""
	for _, rh := range renderedHints {
		candidate := rh
		if left != "" {
			candidate = left + "   " + rh
		}
		reserve := 0
		if scrollInfo != "" {
			reserve = DisplayWidth(scrollInfo) + 2
		}
		if DisplayWidth(candidate)+reserve <= width {
			left = candidate
		} else {
			break
		}
	}

	if left == "" && len(renderedHints) > 0 {
		left = Truncate(renderedHints[0], width)
	}

	if scrollInfo != "" {
		right := t.MutedText.Render(scrollInfo)
		gap := width - DisplayWidth(left) - DisplayWidth(right)
		if gap >= 2 {
			return PadRight(left+strings.Repeat(" ", gap)+right, width)
		}
	}
	return PadRight(left, width)
}

// RenderPipeline renders a compact vertical architecture flow on wide/medium terminals,
// falling back to a plain-text numbered list on narrow terminals.
func RenderPipeline(t Theme, steps []string, width int) []string {
	if len(steps) == 0 || width <= 0 {
		return nil
	}

	if width < 36 {
		out := make([]string, 0, len(steps))
		for i, step := range steps {
			prefix := fmt.Sprintf("%d. ", i+1)
			wrapped := Wrap(step, Clamp(width-len(prefix), 8, width))
			for idx, wl := range wrapped {
				if idx == 0 {
					out = append(out, t.SecondaryText.Render(prefix+wl))
				} else {
					out = append(out, t.SecondaryText.Render(strings.Repeat(" ", len(prefix))+wl))
				}
			}
		}
		return out
	}

	out := make([]string, 0, len(steps)*2)
	for i, step := range steps {
		for _, wl := range Wrap(step, width) {
			out = append(out, t.Body.Render(wl))
		}
		if i < len(steps)-1 {
			out = append(out, "    "+t.Separator.Render("│"))
		}
	}
	return out
}

// JoinTwoPane combines navLines and contentLines with a single vertical separator.
func JoinTwoPane(t Theme, navLines, contentLines []string, navWidth, contentWidth, height int) string {
	if height <= 0 {
		return ""
	}
	sep := t.Separator.Render("│")
	rows := make([]string, 0, height)

	for i := 0; i < height; i++ {
		navCell := strings.Repeat(" ", navWidth)
		if i < len(navLines) {
			navCell = PadRight(navLines[i], navWidth)
		}
		contentCell := strings.Repeat(" ", contentWidth)
		if i < len(contentLines) {
			contentCell = PadRight(contentLines[i], contentWidth)
		}
		rows = append(rows, navCell+"  "+sep+"   "+contentCell)
	}

	return lipgloss.NewStyle().Render(strings.Join(rows, "\n"))
}
