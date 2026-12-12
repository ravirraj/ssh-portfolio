package arcade

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

func TestBrailleAndASCIIFallbackRendering(t *testing.T) {
	c := NewCanvas(10, 5)
	c.Set(0, 0, LayerShip)
	c.Set(1, 3, LayerShip)

	brailleRune, layer := c.Cell(0, 0, false)
	if layer != LayerShip || brailleRune < 0x2800 || brailleRune > 0x28FF {
		t.Fatalf("expected Unicode Braille rune, got %U (layer %d)", brailleRune, layer)
	}

	asciiRune, _ := c.Cell(0, 0, true)
	if asciiRune != '^' {
		t.Fatalf("expected ASCII ship fallback '^', got %q", asciiRune)
	}
}

func TestResponsivePlayfieldAndResizeNotice(t *testing.T) {
	theme := ui.DefaultTheme()
	sizes := [][2]int{{200, 50}, {120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 15}}

	for _, sz := range sizes {
		m := NewModel(123, sz[0], sz[1], DefaultFPS)
		out := m.View(theme)
		lines := strings.Split(out, "\n")
		if len(lines) > sz[1] {
			t.Errorf("arcade at %dx%d exceeded height: %d > %d", sz[0], sz[1], len(lines), sz[1])
		}
		for i, l := range lines {
			if w := ui.DisplayWidth(l); w > sz[0] {
				t.Errorf("arcade at %dx%d line %d exceeded width: %d > %d (%q)", sz[0], sz[1], i, w, sz[0], ansi.Strip(l))
			}
		}
		if !strings.Contains(ansi.Strip(out), "ASTEROID FIELD") {
			t.Errorf("arcade at %dx%d missing title", sz[0], sz[1])
		}
	}

	// Too small terminal shows resize notice and suspends ticks.
	small := NewModel(123, 30, 12, DefaultFPS)
	small.Engine.Reset(true)
	if small.canTick() {
		t.Fatal("expected ticks suspended on 30x12 terminal")
	}
	if !strings.Contains(ansi.Strip(small.View(theme)), "Terminal too small") {
		t.Error("expected resize notice on 30x12 terminal")
	}
}

func TestGameOverRender(t *testing.T) {
	theme := ui.DefaultTheme()
	m := NewModel(123, 100, 30, DefaultFPS)
	m.Engine.State = StateGameOver
	m.Engine.Score = 450
	m.Engine.HighScore = 450
	m.Engine.Ship.Hull = 0
	out := ansi.Strip(m.View(theme))
	if !strings.Contains(out, "GAME OVER") || !strings.Contains(out, "00450") {
		t.Fatalf("expected GAME OVER and score in view, got:\n%s", out)
	}
	if !strings.Contains(out, "R Restart") {
		t.Fatalf("expected R Restart hint in footer, got:\n%s", out)
	}
}

func BenchmarkEngineStepAndRender(b *testing.B) {
	theme := ui.DefaultTheme()
	m := NewModel(42, 100, 30, DefaultFPS)
	m.Engine.Reset(true)
	for i := 0; i < 30; i++ {
		m.Engine.Step()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Engine.Step()
		_ = m.View(theme)
	}
}
