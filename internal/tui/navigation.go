package tui

import (
	"fmt"

	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// SectionID is a stable, order-independent identifier for a portfolio section.
type SectionID int

const (
	SectionOverview SectionID = iota
	SectionProjects
	SectionOpenSource
	SectionStack
	SectionResume
	SectionLinks
	SectionAskAI
	sectionCount
)

// SectionSpec defines a portfolio section's identity, display metadata, command, and search metadata.
type SectionSpec struct {
	ID             SectionID
	Label          string
	CommandID      CommandID
	SearchKeywords []string
	SearchDesc     func(portfolio.Portfolio) string
}

// sectionRegistry is the canonical ordered list of portfolio sections.
// Display order is determined solely by slice order; section identity and behavior use SectionID.
var sectionRegistry = []SectionSpec{
	{
		ID:             SectionOverview,
		Label:          "Overview",
		CommandID:      CmdOverview,
		SearchKeywords: []string{"overview", "bio", "summary", "about", "pune", "sppu"},
		SearchDesc:     func(p portfolio.Portfolio) string { return p.Overview.Role },
	},
	{
		ID:             SectionProjects,
		Label:          "Projects",
		CommandID:      CmdProjects,
		SearchKeywords: []string{"projects", "work", "systems", "fullstack"},
		SearchDesc: func(p portfolio.Portfolio) string {
			return fmt.Sprintf("%d personal engineering projects", len(p.Projects))
		},
	},
	{
		ID:             SectionOpenSource,
		Label:          "Open source",
		CommandID:      CmdOpenSource,
		SearchKeywords: []string{"opensource", "open", "source", "contributions", "prs", "github"},
		SearchDesc: func(p portfolio.Portfolio) string {
			return fmt.Sprintf("%d merged pull requests across %d repositories", p.DocumentedPRCount(), len(p.OpenSource))
		},
	},
	{
		ID:             SectionStack,
		Label:          "Stack",
		CommandID:      CmdStack,
		SearchKeywords: []string{"stack", "tech", "skills", "languages", "tools", "databases"},
		SearchDesc:     func(portfolio.Portfolio) string { return "Languages, backend, frontend, databases, and tools" },
	},
	{
		ID:             SectionResume,
		Label:          "Resume",
		CommandID:      CmdResume,
		SearchKeywords: []string{"resume", "cv", "education", "experience", "leadership"},
		SearchDesc:     func(p portfolio.Portfolio) string { return p.Resume.Education.Degree },
	},
	{
		ID:             SectionLinks,
		Label:          "Links",
		CommandID:      CmdLinks,
		SearchKeywords: []string{"links", "contact", "email", "github", "linkedin", "website"},
		SearchDesc:     func(portfolio.Portfolio) string { return "Website, GitHub, LinkedIn, and Email" },
	},
	{
		ID:             SectionAskAI,
		Label:          "Ask AI",
		CommandID:      CmdAsk,
		SearchKeywords: []string{"ask", "ai", "assistant", "chat", "qa", "question"},
		SearchDesc:     func(portfolio.Portfolio) string { return "Ask AI questions about Raviraj's portfolio" },
	},
}

func navSections() []ui.NavSection {
	out := make([]ui.NavSection, len(sectionRegistry))
	for i, s := range sectionRegistry {
		out[i] = ui.NavSection{
			Number: fmt.Sprintf("%02d", i+1),
			Label:  s.Label,
		}
	}
	return out
}

func sectionDisplayIndex(id SectionID) int {
	for i, s := range sectionRegistry {
		if s.ID == id {
			return i
		}
	}
	return 0
}

func sectionSpecByID(id SectionID) (SectionSpec, string) {
	for i, s := range sectionRegistry {
		if s.ID == id {
			return s, fmt.Sprintf("%02d", i+1)
		}
	}
	return sectionRegistry[0], "01"
}

func sectionByDisplayIndex(idx int) (SectionID, bool) {
	if idx < 0 || idx >= len(sectionRegistry) {
		return SectionOverview, false
	}
	return sectionRegistry[idx].ID, true
}

func sectionByCommandID(cmdID CommandID) (SectionID, bool) {
	for _, s := range sectionRegistry {
		if s.CommandID == cmdID {
			return s.ID, true
		}
	}
	return SectionOverview, false
}

// expandableList encapsulates selection, detail expansion, and detail scroll for list-detail sections.
type expandableList struct {
	selected     int
	expanded     bool
	detailScroll int
}

func (l *expandableList) expand(count int) {
	if count > 0 && !l.expanded {
		l.expanded = true
		l.detailScroll = 0
	}
}

func (l *expandableList) collapse() bool {
	if !l.expanded {
		return false
	}
	l.expanded = false
	l.detailScroll = 0
	return true
}

func (l *expandableList) move(delta, count int) bool {
	if count <= 0 {
		return false
	}
	next := ui.Clamp(l.selected+delta, 0, count-1)
	if next == l.selected {
		return false
	}
	l.selected = next
	return true
}

func (l *expandableList) jump(top bool, count int) {
	if top {
		l.selected = 0
	} else {
		l.selected = max(0, count-1)
	}
}

func (m *Model) switchSection(id SectionID) {
	if id < 0 || int(id) >= int(sectionCount) {
		return
	}
	if m.activeSection == SectionAskAI && id != SectionAskAI {
		m.assistant.cancelActive()
	}
	m.activeSection = id
	m.clampActiveScroll()
}

func (m *Model) activate() {
	if m.focus == FocusNav {
		m.focus = FocusContent
		return
	}

	switch m.activeSection {
	case SectionOverview:
		if m.overviewShortcut == 0 {
			m.switchSection(SectionProjects)
		} else {
			m.switchSection(SectionOpenSource)
		}
	case SectionProjects:
		m.projects.expand(len(m.portfolio.Projects))
	case SectionOpenSource:
		m.prs.expand(m.portfolio.DocumentedPRCount())
	}
}

func (m *Model) back() {
	if m.activeSection == SectionProjects && m.projects.collapse() {
		return
	}
	if m.activeSection == SectionOpenSource && m.prs.collapse() {
		return
	}
	if m.focus == FocusContent {
		m.focus = FocusNav
	}
}

func (m *Model) moveNav(delta int) {
	cur := sectionDisplayIndex(m.activeSection)
	if nextID, ok := sectionByDisplayIndex(cur + delta); ok {
		m.switchSection(nextID)
	}
}

func (m *Model) moveUp() {
	if m.focus == FocusNav {
		m.moveNav(-1)
		return
	}

	switch m.activeSection {
	case SectionOverview:
		if m.overviewShortcut > 0 {
			m.overviewShortcut--
		} else if m.scrollOffsets[SectionOverview] > 0 {
			m.scrollOffsets[SectionOverview]--
		}
	case SectionProjects:
		if m.projects.expanded {
			if m.projects.detailScroll > 0 {
				m.projects.detailScroll--
			}
		} else if m.projects.move(-1, len(m.portfolio.Projects)) {
			m.ensureSelectionVisible(SectionProjects)
		}
	case SectionOpenSource:
		if m.prs.expanded {
			if m.prs.detailScroll > 0 {
				m.prs.detailScroll--
			}
		} else if m.prs.move(-1, m.portfolio.DocumentedPRCount()) {
			m.ensureSelectionVisible(SectionOpenSource)
		}
	case SectionLinks:
		if m.selectedLink > 0 {
			m.selectedLink--
		}
	default:
		if m.scrollOffsets[m.activeSection] > 0 {
			m.scrollOffsets[m.activeSection]--
		}
	}
}

func (m *Model) moveDown() {
	if m.focus == FocusNav {
		m.moveNav(1)
		return
	}

	switch m.activeSection {
	case SectionOverview:
		if m.overviewShortcut < 1 {
			m.overviewShortcut++
			m.ensureSelectionVisible(SectionOverview)
		} else {
			m.scrollOffsets[SectionOverview]++
			m.clampActiveScroll()
		}
	case SectionProjects:
		if m.projects.expanded {
			m.projects.detailScroll++
			m.clampActiveScroll()
		} else if m.projects.move(1, len(m.portfolio.Projects)) {
			m.ensureSelectionVisible(SectionProjects)
		}
	case SectionOpenSource:
		if m.prs.expanded {
			m.prs.detailScroll++
			m.clampActiveScroll()
		} else if m.prs.move(1, m.portfolio.DocumentedPRCount()) {
			m.ensureSelectionVisible(SectionOpenSource)
		}
	case SectionLinks:
		if m.selectedLink < len(m.portfolio.Links)-1 {
			m.selectedLink++
		}
	default:
		m.scrollOffsets[m.activeSection]++
		m.clampActiveScroll()
	}
}

func (m *Model) pageScroll(dir int) {
	if m.focus == FocusNav {
		return
	}
	_, _, bodyH := m.layoutDimensions()
	step := max(1, bodyH-2)
	ptr := m.activeScrollPtr()
	*ptr += dir * step
	m.clampActiveScroll()
}

func (m *Model) jumpEdge(top bool) {
	if m.focus == FocusNav {
		idx := 0
		if !top {
			idx = len(sectionRegistry) - 1
		}
		if id, ok := sectionByDisplayIndex(idx); ok {
			m.switchSection(id)
		}
		return
	}

	switch m.activeSection {
	case SectionProjects:
		if !m.projects.expanded {
			m.projects.jump(top, len(m.portfolio.Projects))
			m.ensureSelectionVisible(SectionProjects)
			return
		}
	case SectionOpenSource:
		if !m.prs.expanded {
			m.prs.jump(top, m.portfolio.DocumentedPRCount())
			m.ensureSelectionVisible(SectionOpenSource)
			return
		}
	case SectionLinks:
		if top {
			m.selectedLink = 0
		} else {
			m.selectedLink = max(0, len(m.portfolio.Links)-1)
		}
		return
	}

	ptr := m.activeScrollPtr()
	if top {
		*ptr = 0
	} else {
		*ptr = 1 << 20
		m.clampActiveScroll()
	}
}

func (m *Model) activeScrollPtr() *int {
	if m.modeState == ModeHelp {
		return &m.helpScroll
	}
	if m.activeSection == SectionProjects && m.projects.expanded {
		return &m.projects.detailScroll
	}
	if m.activeSection == SectionOpenSource && m.prs.expanded {
		return &m.prs.detailScroll
	}
	return &m.scrollOffsets[m.activeSection]
}

func (m *Model) clampActiveScroll() {
	_, contentW, bodyH := m.layoutDimensions()
	var lines []string
	if m.modeState == ModeHelp {
		lines = m.renderHelp(contentW)
	} else {
		lines = m.renderSectionContent(contentW)
	}
	maxOffset := max(0, len(lines)-bodyH)
	ptr := m.activeScrollPtr()
	*ptr = ui.Clamp(*ptr, 0, maxOffset)
}

func (m *Model) ensureSelectionVisible(sec SectionID) {
	_, contentW, bodyH := m.layoutDimensions()
	lines, selStart, selEnd := m.renderSectionContentWithSelection(contentW)
	if selStart < 0 || bodyH <= 0 {
		return
	}
	off := m.scrollOffsets[sec]
	if selStart < off {
		off = selStart
	} else if selEnd >= off+bodyH {
		off = selEnd - bodyH + 1
	}
	maxOffset := max(0, len(lines)-bodyH)
	m.scrollOffsets[sec] = ui.Clamp(off, 0, maxOffset)
}

func (m *Model) applySearchTarget(entry SearchEntry) {
	m.focus = FocusContent
	switch entry.Kind {
	case TargetSection:
		m.switchSection(entry.SectionID)
		m.projects.expanded = false
		m.prs.expanded = false
		m.scrollOffsets[entry.SectionID] = 0
	case TargetProject:
		m.switchSection(SectionProjects)
		m.projects.selected = ui.Clamp(entry.ProjectIdx, 0, max(0, len(m.portfolio.Projects)-1))
		m.projects.expanded = true
		m.projects.detailScroll = 0
		m.prs.expanded = false
	case TargetPR:
		m.switchSection(SectionOpenSource)
		m.prs.selected = ui.Clamp(entry.PRFlatIdx, 0, max(0, m.portfolio.DocumentedPRCount()-1))
		m.prs.expanded = true
		m.prs.detailScroll = 0
		m.projects.expanded = false
	}
}
