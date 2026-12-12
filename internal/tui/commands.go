package tui

import (
	"sort"
	"strings"
)

// CommandID identifies an explicit internal application command.
type CommandID int

const (
	CmdOverview CommandID = iota
	CmdProjects
	CmdOpenSource
	CmdStack
	CmdResume
	CmdLinks
	CmdAsk
	CmdHelp
	CmdQuit
	CmdSpace
)

// Command describes a registered internal command.
type Command struct {
	ID          CommandID
	Name        string
	Aliases     []string
	Description string
	Hidden      bool
}

// CommandRegistry holds all allowed internal application commands.
type CommandRegistry struct {
	commands []Command
}

// NewCommandRegistry returns the centralized registry of public portfolio commands.
func NewCommandRegistry() CommandRegistry {
	return CommandRegistry{
		commands: []Command{
			{ID: CmdOverview, Name: "overview", Description: "Open Overview"},
			{ID: CmdProjects, Name: "projects", Description: "Browse personal projects"},
			{ID: CmdOpenSource, Name: "opensource", Description: "Browse open-source contributions"},
			{ID: CmdStack, Name: "stack", Description: "View technology stack"},
			{ID: CmdResume, Name: "resume", Description: "View résumé"},
			{ID: CmdLinks, Name: "links", Description: "View public links"},
			{ID: CmdAsk, Name: "ask", Description: "Ask AI about Raviraj's work"},
			{ID: CmdHelp, Name: "help", Aliases: []string{"h"}, Description: "Open keyboard shortcuts help"},
			{ID: CmdQuit, Name: "quit", Aliases: []string{"q"}, Description: "Gracefully disconnect"},
			{ID: CmdSpace, Name: "space", Description: "Launch hidden arcade", Hidden: true},
		},
	}
}

// Suggestions returns matching public commands ordered deterministically for rawInput.
// Hidden commands are never exposed in autocomplete.
func (r CommandRegistry) Suggestions(rawInput string) []Command {
	q := strings.TrimSpace(strings.ToLower(rawInput))
	if q == "" {
		out := make([]Command, 0, len(r.commands))
		for _, c := range r.commands {
			if !c.Hidden {
				out = append(out, c)
			}
		}
		return out
	}

	type scored struct {
		cmd   Command
		score int
		idx   int
	}
	var matches []scored
	for i, c := range r.commands {
		if c.Hidden {
			continue
		}
		score := 0
		if c.Name == q {
			score = 1000
		} else if strings.HasPrefix(c.Name, q) {
			score = 700
		} else if strings.Contains(c.Name, q) {
			score = 400
		} else {
			for _, a := range c.Aliases {
				if a == q {
					score = max(score, 900)
				} else if strings.HasPrefix(a, q) {
					score = max(score, 600)
				}
			}
			if score == 0 && strings.Contains(strings.ToLower(c.Description), q) {
				score = 200
			}
		}
		if score > 0 {
			matches = append(matches, scored{cmd: c, score: score, idx: i})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].idx < matches[j].idx
	})

	out := make([]Command, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.cmd)
	}
	return out
}

// ResolveExact resolves an exact command name or alias. Returns false for partial or unknown inputs.
func (r CommandRegistry) ResolveExact(rawInput string) (Command, bool) {
	q := strings.TrimSpace(strings.ToLower(rawInput))
	if q == "" {
		return Command{}, false
	}
	for _, c := range r.commands {
		if c.Name == q {
			return c, true
		}
		for _, a := range c.Aliases {
			if a == q {
				return c, true
			}
		}
	}
	return Command{}, false
}
