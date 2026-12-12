package portfolio

import "testing"

func TestLoadPortfolio(t *testing.T) {
	p, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if got := p.SectionCount(); got != 6 {
		t.Errorf("SectionCount() = %d, want 6", got)
	}
	if p.ContentCount() == 0 {
		t.Error("ContentCount() = 0, want > 0")
	}
	if p.Overview.Name != "Raviraj Patil" {
		t.Errorf("Overview.Name = %q, want Raviraj Patil", p.Overview.Name)
	}
	if len(p.Projects) != 4 {
		t.Errorf("len(Projects) = %d, want 4", len(p.Projects))
	}
	for _, proj := range p.Projects {
		if proj.Overview == "" || len(proj.KeyDecisions) == 0 || len(proj.Pipeline) == 0 {
			t.Errorf("project %q missing Phase 3 detail fields", proj.Title)
		}
	}
	if p.DocumentedPRCount() != 5 {
		t.Errorf("DocumentedPRCount() = %d, want 5", p.DocumentedPRCount())
	}
	if len(p.OpenSource) != 2 {
		t.Errorf("len(OpenSource) = %d, want 2", len(p.OpenSource))
	}
	for _, c := range p.OpenSource {
		for _, pr := range c.PRs {
			if pr.Status != "Merged" || pr.Problem == "" || len(pr.Changes) == 0 || pr.Significance == "" {
				t.Errorf("PR #%d missing Phase 3 detail fields", pr.Number)
			}
		}
	}
}

func TestValidateRejectsDuplicateSlugAndMissingFields(t *testing.T) {
	p := Default()
	p.Projects[1].Slug = p.Projects[0].Slug
	if err := p.Validate(); err == nil {
		t.Fatal("expected error for duplicate project slug")
	}

	p2 := Portfolio{}
	if err := p2.Validate(); err == nil {
		t.Fatal("expected error for empty portfolio")
	}
}
