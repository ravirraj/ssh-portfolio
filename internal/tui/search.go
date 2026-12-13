package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ravirraj/tui-portfolio/internal/portfolio"
)

// SearchTargetKind identifies what a search result navigates to.
type SearchTargetKind int

const (
	TargetSection SearchTargetKind = iota
	TargetProject
	TargetPR
)

// SearchEntry is an immutable indexed item in the portfolio search index.
type SearchEntry struct {
	Kind        SearchTargetKind
	SectionID   SectionID
	ProjectIdx  int
	PRFlatIdx   int
	Order       int
	Title       string
	Subtitle    string
	Category    string
	Identifiers []string
	Tokens      []string
	Description string
}

// SearchResult is a ranked match returned by SearchIndex.Query.
type SearchResult struct {
	Entry SearchEntry
	Score int
}

// SearchIndex is an immutable, in-memory search index built from static portfolio data.
type SearchIndex struct {
	entries []SearchEntry
}

// NewSearchIndex builds an immutable search index from p.
func NewSearchIndex(p portfolio.Portfolio) SearchIndex {
	var entries []SearchEntry
	order := 0

	// 1. Sections (built from canonical sectionRegistry)
	for i, spec := range sectionRegistry {
		num := fmt.Sprintf("%02d", i+1)
		desc := ""
		if spec.SearchDesc != nil {
			desc = spec.SearchDesc(p)
		}
		entries = append(entries, SearchEntry{
			Kind:        TargetSection,
			SectionID:   spec.ID,
			Order:       order,
			Title:       spec.Label,
			Subtitle:    desc,
			Category:    "Section",
			Identifiers: []string{num, strings.ToLower(spec.Label)},
			Tokens:      spec.SearchKeywords,
			Description: desc,
		})
		order++
	}

	// 2. Projects
	for i, proj := range p.Projects {
		entries = append(entries, SearchEntry{
			Kind:        TargetProject,
			SectionID:   SectionProjects,
			ProjectIdx:  i,
			Order:       order,
			Title:       proj.Title,
			Subtitle:    proj.Tagline,
			Category:    "Project",
			Identifiers: []string{strings.ToLower(proj.Slug), strings.ToLower(proj.Title), proj.Year},
			Tokens:      append(append([]string(nil), proj.Stack...), proj.Category, proj.Role),
			Description: strings.Join([]string{proj.Overview, proj.Tagline, proj.Problem}, " "),
		})
		order++
	}

	// 3. Open-Source PRs
	flatPR := 0
	for _, contrib := range p.OpenSource {
		for _, pr := range contrib.PRs {
			numStr := strconv.Itoa(pr.Number)
			hashNum := "#" + numStr
			entries = append(entries, SearchEntry{
				Kind:        TargetPR,
				SectionID:   SectionOpenSource,
				PRFlatIdx:   flatPR,
				Order:       order,
				Title:       fmt.Sprintf("%s %s — %s", contrib.Company, hashNum, pr.Title),
				Subtitle:    fmt.Sprintf("%s · %s", pr.Status, pr.MergedAt),
				Category:    "PR",
				Identifiers: []string{hashNum, numStr, strings.ToLower(contrib.Company)},
				Tokens:      append(append([]string(nil), contrib.Stack...), contrib.Company, pr.Status),
				Description: strings.Join([]string{pr.Description, pr.Problem, pr.Significance, contrib.ProductSummary}, " "),
			})
			order++
			flatPR++
		}
	}

	return SearchIndex{entries: entries}
}

const maxSearchResults = 12

// Query returns deterministically ranked results for rawQuery.
// Empty queries return curated quick-jump suggestions.
func (idx SearchIndex) Query(rawQuery string) []SearchResult {
	q := strings.TrimSpace(strings.ToLower(rawQuery))
	if q == "" {
		var defaults []SearchResult
		for _, e := range idx.entries {
			if e.Kind == TargetProject {
				defaults = append(defaults, SearchResult{Entry: e, Score: 100})
			}
		}
		for _, e := range idx.entries {
			if e.Kind == TargetSection && (e.SectionID == SectionOpenSource || e.SectionID == SectionResume) {
				defaults = append(defaults, SearchResult{Entry: e, Score: 50})
			}
		}
		if len(defaults) > maxSearchResults {
			defaults = defaults[:maxSearchResults]
		}
		return defaults
	}

	tokens := strings.Fields(q)
	if len(tokens) == 0 {
		return nil
	}

	var results []SearchResult
	for _, e := range idx.entries {
		score, ok := scoreEntry(e, q, tokens)
		if ok {
			results = append(results, SearchResult{Entry: e, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Entry.Order < results[j].Entry.Order
	})

	if len(results) > maxSearchResults {
		results = results[:maxSearchResults]
	}
	return results
}

func scoreEntry(e SearchEntry, fullQuery string, tokens []string) (int, bool) {
	titleLower := strings.ToLower(e.Title)
	catLower := strings.ToLower(e.Category)
	descLower := strings.ToLower(e.Description)

	techLower := make([]string, 0, len(e.Tokens))
	for _, t := range e.Tokens {
		techLower = append(techLower, strings.ToLower(t))
	}
	idLower := make([]string, 0, len(e.Identifiers))
	for _, id := range e.Identifiers {
		idLower = append(idLower, strings.ToLower(id))
	}

	totalScore := 0
	for _, tok := range tokens {
		tokScore := 0

		// 1. Exact title or identifier match.
		if titleLower == tok {
			tokScore = max(tokScore, 1000)
		}
		for _, id := range idLower {
			if id == tok {
				tokScore = max(tokScore, 1000)
			} else if strings.HasPrefix(id, tok) {
				tokScore = max(tokScore, 700)
			}
		}

		// 2. Title prefix match.
		if strings.HasPrefix(titleLower, tok) {
			tokScore = max(tokScore, 700)
		}

		// 3. Title token / substring match.
		if strings.Contains(titleLower, tok) {
			tokScore = max(tokScore, 500)
		}

		// 4. Technology and category matches.
		if strings.Contains(catLower, tok) {
			tokScore = max(tokScore, 300)
		}
		for _, tl := range techLower {
			if tl == tok {
				tokScore = max(tokScore, 350)
			} else if strings.Contains(tl, tok) {
				tokScore = max(tokScore, 300)
			}
		}

		// 5. Description match.
		if strings.Contains(descLower, tok) {
			tokScore = max(tokScore, 150)
		}

		if tokScore == 0 {
			return 0, false
		}
		totalScore += tokScore
	}

	// Bonus if full multi-word query matches title prefix/exact.
	if titleLower == fullQuery {
		totalScore += 500
	} else if strings.HasPrefix(titleLower, fullQuery) {
		totalScore += 200
	}

	return totalScore, true
}
