package portfolio

import (
	"errors"
	"fmt"
	"strings"
)

// Portfolio is the typed root model for all static portfolio content.
type Portfolio struct {
	Overview   Overview
	Projects   []Project
	OpenSource []Contribution
	Stack      []StackGroup
	Resume     Resume
	Links      []Link
}

// Overview holds the primary identity and bio shown in the overview section.
type Overview struct {
	Name           string
	Monogram       string
	Role           string
	HeadlineLead   string
	HeadlineRest   string
	Bio            string
	About          []string
	Availability   Availability
	Location       string
	Email          string
	GitHubUsername string
	SiteURL        string
}

// Availability describes current hiring/collaboration status.
type Availability struct {
	Active bool
	Label  string
}

// Metric captures a verified benchmark or architectural property for a project.
type Metric struct {
	Label string
	Value string
}

// Project describes a featured engineering project.
type Project struct {
	Slug              string
	Title             string
	Tagline           string
	Overview          string
	Year              string
	Role              string
	Category          string
	Featured          bool
	Order             int
	Stack             []string
	Metrics           []Metric
	RepoURL           string
	Problem           string
	Pipeline          []string
	TechnicalApproach []string
	KeyDecisions      []string
	BenchmarkNote     string
}

// PullRequest documents a merged open-source pull request.
type PullRequest struct {
	Number       int
	Title        string
	Status       string
	URL          string
	MergedAt     string
	Description  string
	Problem      string
	Changes      []string
	Significance string
	Validation   string
}

// Contribution groups open-source PRs by organization/repository.
type Contribution struct {
	Company        string
	RepoURL        string
	Role           string
	Period         string
	ProductSummary string
	Stack          []string
	PRs            []PullRequest
}

// StackGroup represents a categorized list of technologies.
type StackGroup struct {
	Label string
	Items []string
}

// Education holds academic background details.
type Education struct {
	School   string
	Monogram string
	Degree   string
	Location string
	Period   string
}

// Leadership holds extracurricular technical leadership details.
type Leadership struct {
	Title  string
	Detail string
}

// Resume aggregates education and leadership alongside references to stack & OSS.
type Resume struct {
	Education  Education
	Leadership Leadership
}

// Link represents a public profile or contact link.
type Link struct {
	Label string
	URL   string
}

// SectionCount returns the number of primary portfolio sections populated.
func (p Portfolio) SectionCount() int {
	count := 0
	if p.Overview.Name != "" {
		count++
	}
	if len(p.Projects) > 0 {
		count++
	}
	if len(p.OpenSource) > 0 {
		count++
	}
	if len(p.Stack) > 0 {
		count++
	}
	if p.Resume.Education.School != "" {
		count++
	}
	if len(p.Links) > 0 {
		count++
	}
	return count
}

// DocumentedPRCount returns the total number of documented open-source pull requests.
func (p Portfolio) DocumentedPRCount() int {
	total := 0
	for _, c := range p.OpenSource {
		total += len(c.PRs)
	}
	return total
}

// ContentCount returns the total number of portfolio items (projects, PRs, stack items, links).
func (p Portfolio) ContentCount() int {
	total := len(p.Projects) + len(p.Links) + p.DocumentedPRCount()
	for _, g := range p.Stack {
		total += len(g.Items)
	}
	return total
}

// Validate verifies that all required portfolio sections and fields are present and well-formed.
func (p Portfolio) Validate() error {
	var errs []error

	if strings.TrimSpace(p.Overview.Name) == "" {
		errs = append(errs, errors.New("overview.name is required"))
	}
	if strings.TrimSpace(p.Overview.Role) == "" {
		errs = append(errs, errors.New("overview.role is required"))
	}
	if strings.TrimSpace(p.Overview.Email) == "" {
		errs = append(errs, errors.New("overview.email is required"))
	}
	if len(p.Overview.About) == 0 {
		errs = append(errs, errors.New("overview.about must not be empty"))
	}

	if len(p.Projects) == 0 {
		errs = append(errs, errors.New("projects must not be empty"))
	}
	seenSlugs := make(map[string]struct{}, len(p.Projects))
	for i, proj := range p.Projects {
		if strings.TrimSpace(proj.Slug) == "" {
			errs = append(errs, fmt.Errorf("projects[%d].slug is required", i))
		} else if _, dup := seenSlugs[proj.Slug]; dup {
			errs = append(errs, fmt.Errorf("duplicate project slug %q", proj.Slug))
		} else {
			seenSlugs[proj.Slug] = struct{}{}
		}
		if strings.TrimSpace(proj.Title) == "" {
			errs = append(errs, fmt.Errorf("projects[%d].title is required", i))
		}
		if strings.TrimSpace(proj.RepoURL) == "" {
			errs = append(errs, fmt.Errorf("projects[%d].repo_url is required", i))
		}
		if len(proj.Stack) == 0 {
			errs = append(errs, fmt.Errorf("projects[%d].stack must not be empty", i))
		}
		if strings.TrimSpace(proj.Overview) == "" {
			errs = append(errs, fmt.Errorf("projects[%d].overview is required", i))
		}
		if len(proj.KeyDecisions) == 0 {
			errs = append(errs, fmt.Errorf("projects[%d].key_decisions must not be empty", i))
		}
	}

	if len(p.OpenSource) == 0 {
		errs = append(errs, errors.New("open_source must not be empty"))
	}
	for i, contrib := range p.OpenSource {
		if strings.TrimSpace(contrib.Company) == "" {
			errs = append(errs, fmt.Errorf("open_source[%d].company is required", i))
		}
		if len(contrib.PRs) == 0 {
			errs = append(errs, fmt.Errorf("open_source[%d].prs must not be empty", i))
		}
		for j, pr := range contrib.PRs {
			if pr.Number <= 0 {
				errs = append(errs, fmt.Errorf("open_source[%d].prs[%d].number must be positive", i, j))
			}
			if strings.TrimSpace(pr.Status) == "" {
				errs = append(errs, fmt.Errorf("open_source[%d].prs[%d].status is required", i, j))
			}
			if strings.TrimSpace(pr.URL) == "" {
				errs = append(errs, fmt.Errorf("open_source[%d].prs[%d].url is required", i, j))
			}
		}
	}

	if len(p.Stack) == 0 {
		errs = append(errs, errors.New("stack must not be empty"))
	}
	for i, group := range p.Stack {
		if strings.TrimSpace(group.Label) == "" {
			errs = append(errs, fmt.Errorf("stack[%d].label is required", i))
		}
		if len(group.Items) == 0 {
			errs = append(errs, fmt.Errorf("stack[%d].items must not be empty", i))
		}
	}

	if strings.TrimSpace(p.Resume.Education.School) == "" {
		errs = append(errs, errors.New("resume.education.school is required"))
	}
	if strings.TrimSpace(p.Resume.Education.Degree) == "" {
		errs = append(errs, errors.New("resume.education.degree is required"))
	}

	if len(p.Links) == 0 {
		errs = append(errs, errors.New("links must not be empty"))
	}
	for i, link := range p.Links {
		if strings.TrimSpace(link.Label) == "" || strings.TrimSpace(link.URL) == "" {
			errs = append(errs, fmt.Errorf("links[%d] label and url are required", i))
		}
	}

	return errors.Join(errs...)
}
