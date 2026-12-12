package ui

import (
	"strings"
	"testing"
)

func TestUnicodeDisplayWidthAndTruncation(t *testing.T) {
	// Multi-byte UTF-8 box drawing, bullet, and CJK characters.
	s := "│ ● 日本語テスト"
	if w := DisplayWidth(s); w != 16 {
		t.Fatalf("DisplayWidth(%q) = %d, want 16", s, w)
	}

	trunc := Truncate(s, 8)
	if DisplayWidth(trunc) > 8 {
		t.Fatalf("Truncate(%q, 8) exceeded width: %d (%q)", s, DisplayWidth(trunc), trunc)
	}
	if !strings.HasSuffix(trunc, "…") {
		t.Errorf("expected ellipsis suffix, got %q", trunc)
	}

	// Styled ANSI string width must ignore escape codes.
	theme := DefaultTheme()
	styled := theme.AccentLabel.Render("BACKEND")
	if w := DisplayWidth(styled); w != 7 {
		t.Fatalf("DisplayWidth(styled) = %d, want 7", w)
	}
	if padded := PadRight(styled, 12); DisplayWidth(padded) != 12 {
		t.Fatalf("PadRight(styled, 12) width = %d, want 12", DisplayWidth(padded))
	}
}

func TestWrapRespectsMaxWidth(t *testing.T) {
	text := "EchoID measures in-memory fingerprint hash lookup at 0.12 ms across 50 songs."
	lines := Wrap(text, 28)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped lines, got %v", lines)
	}
	for _, l := range lines {
		if w := DisplayWidth(l); w > 28 {
			t.Errorf("wrapped line exceeded 28 cells (%d): %q", w, l)
		}
	}
}
