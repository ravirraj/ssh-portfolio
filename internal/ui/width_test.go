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

func TestSafeHyperlinksAndPipelineFallback(t *testing.T) {
	// Valid HTTPS & mailto links produce OSC 8 sequences with unchanged display width.
	link := Hyperlink("https://ravirraj.dev", "https://ravirraj.dev")
	if !strings.Contains(link, "\x1b]8;;https://ravirraj.dev") {
		t.Errorf("expected OSC 8 hyperlink, got %q", link)
	}
	if w := DisplayWidth(link); w != len("https://ravirraj.dev") {
		t.Errorf("OSC 8 hyperlink changed display width: got %d, want %d", w, len("https://ravirraj.dev"))
	}

	// Unsafe schemes or control characters are rejected cleanly.
	if ValidPublicURL("javascript:alert(1)") {
		t.Error("expected javascript: URL to be rejected")
	}
	if ValidPublicURL("https://example.com/\x1b[31m") {
		t.Error("expected URL with control character to be rejected")
	}
	fallback := Hyperlink("javascript:alert(1)", "bad\x1burl")
	if strings.Contains(fallback, "\x1b") {
		t.Errorf("expected control chars stripped from fallback, got %q", fallback)
	}

	// Narrow pipeline falls back to numbered list without pipe connectors.
	theme := DefaultTheme()
	steps := []string{"Audio input", "FFmpeg decoding", "Indexed matching"}
	narrow := RenderPipeline(theme, steps, 28)
	if len(narrow) != 3 || strings.Contains(strings.Join(narrow, "\n"), "│") {
		t.Errorf("expected numbered plain-text fallback at width 28, got %v", narrow)
	}
	wide := RenderPipeline(theme, steps, 50)
	if !strings.Contains(strings.Join(wide, "\n"), "│") {
		t.Errorf("expected vertical connector at width 50, got %v", wide)
	}
}

func TestSanitizeStreamChunkFragments(t *testing.T) {
	// CSI and OSC sequences split across chunks must be stripped cleanly while preserving newlines.
	s1, p1 := SanitizeStreamChunk("", "Hello \x1b")
	s2, p2 := SanitizeStreamChunk(p1, "[31mworld\x1b]8;;https://evil.com\x07!\nNext")
	if p2 != "" {
		t.Fatalf("expected empty pending buffer, got %q", p2)
	}
	if s1+s2 != "Hello world!\nNext" {
		t.Fatalf("got %q, want %q", s1+s2, "Hello world!\nNext")
	}
}
