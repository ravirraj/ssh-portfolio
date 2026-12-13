package tui

import (
	"fmt"
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func (m Model) renderSectionContent(width int) []string {
	lines, _, _ := m.renderSectionContentWithSelection(width)
	return lines
}

func (m Model) renderSectionContentWithSelection(width int) (lines []string, selStart, selEnd int) {
	if width <= 0 {
		return nil, -1, -1
	}
	selStart, selEnd = -1, -1

	spec, num := sectionSpecByID(m.activeSection)
	lines = []string{
		ui.RenderSectionHeading(m.theme, num, spec.Label, width),
		"",
	}

	var body []string
	var bodyStart, bodyEnd int
	switch m.activeSection {
	case SectionOverview:
		body, bodyStart, bodyEnd = m.renderOverview(width)
	case SectionProjects:
		body, bodyStart, bodyEnd = m.renderProjects(width)
	case SectionOpenSource:
		body, bodyStart, bodyEnd = m.renderOpenSource(width)
	case SectionStack:
		body = m.renderStack(width)
		bodyStart, bodyEnd = -1, -1
	case SectionResume:
		body = m.renderResume(width)
		bodyStart, bodyEnd = -1, -1
	case SectionLinks:
		body, bodyStart, bodyEnd = m.renderLinks(width)
	case SectionAskAI:
		body = m.renderAssistant(width)
		bodyStart, bodyEnd = -1, -1
	}

	if bodyStart >= 0 {
		selStart = len(lines) + bodyStart
		selEnd = len(lines) + bodyEnd
	}
	lines = append(lines, body...)
	return lines, selStart, selEnd
}

func (m Model) renderOverview(width int) ([]string, int, int) {
	ov := m.portfolio.Overview
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(ov.Name+"."), width))
	lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render("BACKEND / SYSTEMS / FULL-STACK"), width))
	lines = append(lines, "")

	headline := ov.HeadlineLead + " " + ov.HeadlineRest
	for _, wl := range ui.Wrap(headline, width) {
		lines = append(lines, m.theme.Body.Render(wl))
	}

	if len(ov.About) > 0 {
		lines = append(lines, "")
		for _, wl := range ui.Wrap(ov.About[0], width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
	lines = append(lines, "")

	metrics := []ui.MetricItem{
		{
			Value: fmt.Sprintf("%02d", len(m.portfolio.Projects)),
			Label: "Personal projects",
		},
		{
			Value: fmt.Sprintf("%02d", m.portfolio.DocumentedPRCount()),
			Label: "Documented PRs",
		},
	}
	lines = append(lines, ui.RenderMetricPair(m.theme, metrics, width)...)

	lines = append(lines, "")
	lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
	lines = append(lines, "")

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("INTERESTS"), width))
	interests := []string{
		"Concurrent systems in Go",
		"Real-time WebSocket applications",
		"Developer tooling & open source",
	}
	for _, f := range interests {
		for _, wl := range ui.Wrap(f, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if ov.Availability.Active {
		lines = append(lines, "")
		status := m.theme.AccentLabel.Render("● ") + m.theme.SecondaryText.Render(ov.Availability.Label+" · "+ov.Location)
		lines = append(lines, ui.Truncate(status, width))
	}

	lines = append(lines, "")
	contentFocused := m.focus == FocusContent
	shortcuts := []struct {
		title string
		meta  string
	}{
		{title: "Explore Projects", meta: fmt.Sprintf("%02d", len(m.portfolio.Projects))},
		{title: "Explore Open Source", meta: fmt.Sprintf("%02d PRs", m.portfolio.DocumentedPRCount())},
	}

	selStart, selEnd := -1, -1
	for i, sc := range shortcuts {
		selected := i == m.overviewShortcut
		if selected {
			selStart = len(lines)
			selEnd = len(lines)
		}
		lines = append(lines, ui.RenderSelectedRow(m.theme, sc.title, sc.meta, selected, contentFocused, width)...)
	}

	return lines, selStart, selEnd
}

func (m Model) renderProjects(width int) ([]string, int, int) {
	if len(m.portfolio.Projects) == 0 {
		return []string{ui.Truncate(m.theme.MutedText.Render("No projects listed."), width)}, -1, -1
	}
	if m.projects.expanded && m.projects.selected >= 0 && m.projects.selected < len(m.portfolio.Projects) {
		return m.renderProjectDetail(m.portfolio.Projects[m.projects.selected], width), -1, -1
	}

	var lines []string
	contentFocused := m.focus == FocusContent
	selStart, selEnd := -1, -1

	for i, proj := range m.portfolio.Projects {
		selected := i == m.projects.selected
		if selected {
			selStart = len(lines)
		}
		meta := fmt.Sprintf("%s · %s", proj.Year, proj.Category)
		lines = append(lines, ui.RenderSelectedRow(m.theme, proj.Title, meta, selected, contentFocused, width)...)

		for _, wl := range ui.Wrap(proj.Tagline, ui.Clamp(width-2, 10, width)) {
			lines = append(lines, "  "+m.theme.SecondaryText.Render(wl))
		}
		for _, tl := range ui.RenderTechLabels(m.theme, proj.Stack, ui.Clamp(width-2, 10, width)) {
			lines = append(lines, "  "+tl)
		}
		if selected {
			selEnd = len(lines) - 1
		}

		if i < len(m.portfolio.Projects)-1 {
			lines = append(lines, "")
		}
	}

	return lines, selStart, selEnd
}

func (m Model) renderProjectDetail(proj portfolio.Project, width int) []string {
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(proj.Title), width))
	meta := fmt.Sprintf("%s · %s · %s", proj.Year, proj.Role, proj.Category)
	lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(meta), width))
	lines = append(lines, "")

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("OVERVIEW"), width))
	for _, wl := range ui.Wrap(proj.Overview, width) {
		lines = append(lines, m.theme.Body.Render(wl))
	}

	if len(proj.Metrics) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
		lines = append(lines, "")
		items := make([]ui.MetricItem, 0, len(proj.Metrics))
		for _, met := range proj.Metrics {
			items = append(items, ui.MetricItem{Value: met.Value, Label: met.Label})
		}
		lines = append(lines, ui.RenderMetricPair(m.theme, items, width)...)
	}

	if proj.Problem != "" {
		lines = append(lines, "")
		lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("PROBLEM"), width))
		for _, wl := range ui.Wrap(proj.Problem, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if len(proj.Pipeline) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("ARCHITECTURE"), width))
		lines = append(lines, ui.RenderPipeline(m.theme, proj.Pipeline, width)...)
	}

	if len(proj.TechnicalApproach) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("TECHNICAL APPROACH"), width))
		lines = append(lines, m.renderBulletList(proj.TechnicalApproach, width)...)
	}

	if len(proj.KeyDecisions) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("KEY DECISIONS"), width))
		lines = append(lines, m.renderBulletList(proj.KeyDecisions, width)...)
	}

	if proj.BenchmarkNote != "" {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("BENCHMARK SCOPE"), width))
		for _, wl := range ui.Wrap(proj.BenchmarkNote, width) {
			lines = append(lines, m.theme.MutedText.Render(wl))
		}
	}

	if len(proj.Stack) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("STACK"), width))
		lines = append(lines, ui.RenderTechLabels(m.theme, proj.Stack, width)...)
	}

	if proj.RepoURL != "" {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("REPOSITORY"), width))
		lines = append(lines, ui.Truncate(m.theme.Body.Render(ui.Hyperlink(proj.RepoURL, proj.RepoURL)), width))
	}

	return lines
}

func (m Model) renderBulletList(items []string, width int) []string {
	var lines []string
	for _, item := range items {
		wrapped := ui.Wrap(item, ui.Clamp(width-2, 10, width))
		for idx, wl := range wrapped {
			prefix := "  "
			if idx == 0 {
				prefix = "• "
			}
			lines = append(lines, m.theme.SecondaryText.Render(prefix+wl))
		}
	}
	return lines
}

func (m Model) findPRByFlatIndex(target int) (portfolio.Contribution, portfolio.PullRequest, bool) {
	idx := 0
	for _, contrib := range m.portfolio.OpenSource {
		for _, pr := range contrib.PRs {
			if idx == target {
				return contrib, pr, true
			}
			idx++
		}
	}
	return portfolio.Contribution{}, portfolio.PullRequest{}, false
}

func (m Model) renderOpenSource(width int) ([]string, int, int) {
	if len(m.portfolio.OpenSource) == 0 {
		return []string{ui.Truncate(m.theme.MutedText.Render("No open-source contributions listed."), width)}, -1, -1
	}
	if m.prs.expanded {
		if contrib, pr, ok := m.findPRByFlatIndex(m.prs.selected); ok {
			return m.renderPRDetail(contrib, pr, width), -1, -1
		}
	}

	var lines []string
	contentFocused := m.focus == FocusContent
	selStart, selEnd := -1, -1
	flatIdx := 0

	for i, contrib := range m.portfolio.OpenSource {
		countLabel := fmt.Sprintf("%d PRs · %s", len(contrib.PRs), contrib.Period)
		if len(contrib.PRs) == 1 {
			countLabel = fmt.Sprintf("1 PR · %s", contrib.Period)
		}
		header := m.theme.SectionTitle.Render(contrib.Company)
		meta := m.theme.MutedText.Render(countLabel)
		if ui.DisplayWidth(header)+2+ui.DisplayWidth(meta) <= width {
			gap := width - ui.DisplayWidth(header) - ui.DisplayWidth(meta)
			lines = append(lines, header+strings.Repeat(" ", gap)+meta)
		} else {
			lines = append(lines, ui.Truncate(header, width))
		}

		for _, wl := range ui.Wrap(contrib.ProductSummary, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
		lines = append(lines, ui.RenderTechLabels(m.theme, contrib.Stack, width)...)
		lines = append(lines, "")

		for _, pr := range contrib.PRs {
			selected := flatIdx == m.prs.selected
			if selected {
				selStart = len(lines)
			}
			prTitle := fmt.Sprintf("#%d  %s", pr.Number, pr.Title)
			prMeta := fmt.Sprintf("%s · %s", pr.Status, pr.MergedAt)
			lines = append(lines, ui.RenderSelectedRow(m.theme, prTitle, prMeta, selected, contentFocused, width)...)
			if selected {
				selEnd = len(lines) - 1
			}
			flatIdx++
		}

		if i < len(m.portfolio.OpenSource)-1 {
			lines = append(lines, "")
			lines = append(lines, ui.RenderSeparator(m.theme, ui.Clamp(width, 12, 46)))
			lines = append(lines, "")
		}
	}
	return lines, selStart, selEnd
}

func (m Model) renderPRDetail(contrib portfolio.Contribution, pr portfolio.PullRequest, width int) []string {
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(fmt.Sprintf("%s · PR #%d", contrib.Company, pr.Number)), width))
	lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(fmt.Sprintf("%s · %s", pr.Status, pr.MergedAt)), width))
	lines = append(lines, "")
	for _, wl := range ui.Wrap(pr.Title, width) {
		lines = append(lines, m.theme.Body.Render(wl))
	}

	if pr.Problem != "" {
		lines = append(lines, "")
		lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("PROBLEM ADDRESSED"), width))
		for _, wl := range ui.Wrap(pr.Problem, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if len(pr.Changes) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("IMPLEMENTED CHANGES"), width))
		lines = append(lines, m.renderBulletList(pr.Changes, width)...)
	}

	if pr.Significance != "" {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("TECHNICAL SIGNIFICANCE"), width))
		for _, wl := range ui.Wrap(pr.Significance, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if pr.Validation != "" {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("VALIDATION"), width))
		for _, wl := range ui.Wrap(pr.Validation, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if pr.URL != "" {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("PULL REQUEST"), width))
		lines = append(lines, ui.Truncate(m.theme.Body.Render(ui.Hyperlink(pr.URL, pr.URL)), width))
	}

	return lines
}

func (m Model) renderStack(width int) []string {
	if len(m.portfolio.Stack) == 0 {
		return []string{ui.Truncate(m.theme.MutedText.Render("No stack items listed."), width)}
	}
	var lines []string
	for i, group := range m.portfolio.Stack {
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render(strings.ToUpper(group.Label)), width))
		lines = append(lines, ui.RenderTechLabels(m.theme, group.Items, width)...)
		if i < len(m.portfolio.Stack)-1 {
			lines = append(lines, "")
		}
	}
	return lines
}

func (m Model) renderResume(width int) []string {
	r := m.portfolio.Resume
	ov := m.portfolio.Overview
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(ov.Name), width))
	lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(ov.Role), width))
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render(ov.Email+" · "+ov.Location), width))

	lines = append(lines, "")
	lines = append(lines, ui.RenderSeparator(m.theme, ruleW))
	lines = append(lines, "")

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("SUMMARY"), width))
	for _, wl := range ui.Wrap(ov.Bio, width) {
		lines = append(lines, m.theme.SecondaryText.Render(wl))
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("EDUCATION"), width))
	for _, wl := range ui.Wrap(r.Education.School, width) {
		lines = append(lines, m.theme.SectionTitle.Render(wl))
	}
	for _, wl := range ui.Wrap(r.Education.Degree, width) {
		lines = append(lines, m.theme.SecondaryText.Render(wl))
	}
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render(r.Education.Location+" · "+r.Education.Period), width))

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("TECHNICAL SKILLS"), width))
	for _, g := range m.portfolio.Stack {
		prefix := g.Label + ": "
		plain := prefix + strings.Join(g.Items, ", ")
		for idx, wl := range ui.Wrap(plain, width) {
			if idx == 0 && strings.HasPrefix(wl, prefix) {
				rest := strings.TrimPrefix(wl, prefix)
				lines = append(lines, m.theme.Body.Render(prefix)+m.theme.SecondaryText.Render(rest))
			} else {
				lines = append(lines, m.theme.SecondaryText.Render(wl))
			}
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("SELECTED PROJECTS"), width))
	for _, proj := range m.portfolio.Projects {
		line := fmt.Sprintf("• %s (%s) — %s", proj.Title, proj.Year, proj.Tagline)
		for _, wl := range ui.Wrap(line, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("OPEN SOURCE CONTRIBUTIONS"), width))
	for _, c := range m.portfolio.OpenSource {
		line := fmt.Sprintf("• %s (%s) — %d merged PR(s)", c.Company, c.Period, len(c.PRs))
		for _, wl := range ui.Wrap(line, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("LEADERSHIP"), width))
	lines = append(lines, ui.Truncate(m.theme.SectionTitle.Render(r.Leadership.Title), width))
	for _, wl := range ui.Wrap(r.Leadership.Detail, width) {
		lines = append(lines, m.theme.SecondaryText.Render(wl))
	}

	return lines
}

func (m Model) renderLinks(width int) ([]string, int, int) {
	if len(m.portfolio.Links) == 0 {
		return []string{ui.Truncate(m.theme.MutedText.Render("No links listed."), width)}, -1, -1
	}
	var lines []string
	contentFocused := m.focus == FocusContent
	selStart, selEnd := -1, -1

	for i, link := range m.portfolio.Links {
		selected := i == m.selectedLink
		if selected {
			selStart = len(lines)
		}
		linked := ui.Hyperlink(link.URL, link.URL)
		fitsInline := ui.DisplayWidth("▸ "+link.Label)+3+ui.DisplayWidth(link.URL) <= width
		if fitsInline {
			lines = append(lines, ui.RenderSelectedRow(m.theme, link.Label, linked, selected, contentFocused, width)...)
		} else {
			lines = append(lines, ui.RenderSelectedRow(m.theme, link.Label, "", selected, contentFocused, width)...)
			urlW := ui.Clamp(width-2, 4, width)
			lines = append(lines, "  "+m.theme.MutedText.Render(ui.Hyperlink(link.URL, ui.Truncate(link.URL, urlW))))
		}
		if selected {
			selEnd = len(lines) - 1
		}
	}

	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render("Location: "+m.portfolio.Overview.Location), width))
	return lines, selStart, selEnd
}
