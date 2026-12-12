package tui

import (
	"fmt"
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func (m Model) renderSectionContent(width int) []string {
	if width <= 0 {
		return nil
	}

	sec := sections[m.activeSection]
	lines := []string{
		ui.RenderSectionHeading(m.theme, sec.Number, sec.Label, width),
		"",
	}

	switch m.activeSection {
	case 0:
		lines = append(lines, m.renderOverview(width)...)
	case 1:
		lines = append(lines, m.renderProjects(width)...)
	case 2:
		lines = append(lines, m.renderOpenSource(width)...)
	case 3:
		lines = append(lines, m.renderStack(width)...)
	case 4:
		lines = append(lines, m.renderResume(width)...)
	case 5:
		lines = append(lines, m.renderLinks(width)...)
	}

	return lines
}

func (m Model) renderOverview(width int) []string {
	ov := m.portfolio.Overview
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(ov.Name+"."), width))
	lines = append(lines, "")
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

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("FOCUS"), width))
	focusAreas := []string{
		"Concurrent systems in Go",
		"Real-time WebSocket applications",
		"Developer tooling & open source",
	}
	for _, f := range focusAreas {
		for _, wl := range ui.Wrap(f, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
	}

	if ov.Availability.Active {
		lines = append(lines, "")
		status := m.theme.AccentLabel.Render("● ") + m.theme.SecondaryText.Render(ov.Availability.Label)
		lines = append(lines, ui.Truncate(status, width))
	}

	return lines
}

func (m Model) renderProjects(width int) []string {
	if m.projectExpanded && m.selectedProject >= 0 && m.selectedProject < len(m.portfolio.Projects) {
		return m.renderProjectDetail(m.portfolio.Projects[m.selectedProject], width)
	}

	var lines []string
	contentFocused := m.focus == FocusContent

	for i, proj := range m.portfolio.Projects {
		selected := i == m.selectedProject
		meta := fmt.Sprintf("%s · %s", proj.Year, proj.Category)
		lines = append(lines, ui.RenderSelectedRow(m.theme, proj.Title, meta, selected, contentFocused, width)...)

		for _, wl := range ui.Wrap(proj.Tagline, ui.Clamp(width-2, 10, width)) {
			lines = append(lines, "  "+m.theme.SecondaryText.Render(wl))
		}
		for _, tl := range ui.RenderTechLabels(m.theme, proj.Stack, ui.Clamp(width-2, 10, width)) {
			lines = append(lines, "  "+tl)
		}

		if i < len(m.portfolio.Projects)-1 {
			lines = append(lines, "")
		}
	}

	return lines
}

func (m Model) renderProjectDetail(proj portfolio.Project, width int) []string {
	ruleW := ui.Clamp(width, 12, 46)
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.HeroTitle.Render(proj.Title), width))
	meta := fmt.Sprintf("%s · %s · %s", proj.Year, proj.Role, proj.Category)
	lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(meta), width))
	lines = append(lines, "")

	for _, wl := range ui.Wrap(proj.Tagline, width) {
		lines = append(lines, m.theme.Body.Render(wl))
	}
	if proj.RepoURL != "" {
		lines = append(lines, ui.Truncate(m.theme.MutedText.Render(proj.RepoURL), width))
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

	if len(proj.TechnicalApproach) > 0 {
		lines = append(lines, "")
		lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("TECHNICAL APPROACH"), width))
		for _, step := range proj.TechnicalApproach {
			wrapped := ui.Wrap(step, ui.Clamp(width-2, 10, width))
			for idx, wl := range wrapped {
				prefix := "  "
				if idx == 0 {
					prefix = "• "
				}
				lines = append(lines, m.theme.SecondaryText.Render(prefix+wl))
			}
		}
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

	return lines
}

func (m Model) renderOpenSource(width int) []string {
	var lines []string
	for i, contrib := range m.portfolio.OpenSource {
		header := m.theme.SectionTitle.Render(contrib.Company)
		period := m.theme.MutedText.Render(contrib.Period)
		if ui.DisplayWidth(header)+2+ui.DisplayWidth(period) <= width {
			gap := width - ui.DisplayWidth(header) - ui.DisplayWidth(period)
			lines = append(lines, header+strings.Repeat(" ", gap)+period)
		} else {
			lines = append(lines, ui.Truncate(header, width))
		}

		for _, wl := range ui.Wrap(contrib.ProductSummary, width) {
			lines = append(lines, m.theme.SecondaryText.Render(wl))
		}
		lines = append(lines, "")
		for _, pr := range contrib.PRs {
			line := fmt.Sprintf("#%d  %s (%s)", pr.Number, pr.Title, pr.MergedAt)
			for _, wl := range ui.Wrap(line, width) {
				lines = append(lines, m.theme.Body.Render(wl))
			}
		}

		if i < len(m.portfolio.OpenSource)-1 {
			lines = append(lines, "")
			lines = append(lines, ui.RenderSeparator(m.theme, ui.Clamp(width, 12, 46)))
			lines = append(lines, "")
		}
	}
	return lines
}

func (m Model) renderStack(width int) []string {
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
	var lines []string

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("EDUCATION"), width))
	for _, wl := range ui.Wrap(r.Education.School, width) {
		lines = append(lines, m.theme.SectionTitle.Render(wl))
	}
	for _, wl := range ui.Wrap(r.Education.Degree, width) {
		lines = append(lines, m.theme.SecondaryText.Render(wl))
	}
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render(r.Education.Location+" · "+r.Education.Period), width))

	lines = append(lines, "")
	lines = append(lines, ui.RenderSeparator(m.theme, ui.Clamp(width, 12, 46)))
	lines = append(lines, "")

	lines = append(lines, ui.Truncate(m.theme.Eyebrow.Render("LEADERSHIP"), width))
	lines = append(lines, ui.Truncate(m.theme.SectionTitle.Render(r.Leadership.Title), width))
	for _, wl := range ui.Wrap(r.Leadership.Detail, width) {
		lines = append(lines, m.theme.SecondaryText.Render(wl))
	}

	return lines
}

func (m Model) renderLinks(width int) []string {
	var lines []string
	for _, link := range m.portfolio.Links {
		label := ui.PadRight(m.theme.AccentLabel.Render(link.Label), 12)
		url := m.theme.Body.Render(link.URL)
		if ui.DisplayWidth(label)+ui.DisplayWidth(url) <= width {
			lines = append(lines, label+url)
		} else {
			lines = append(lines, ui.Truncate(m.theme.AccentLabel.Render(link.Label), width))
			lines = append(lines, ui.Truncate(url, width))
		}
	}
	lines = append(lines, "")
	lines = append(lines, ui.Truncate(m.theme.MutedText.Render("Location: "+m.portfolio.Overview.Location), width))
	return lines
}
