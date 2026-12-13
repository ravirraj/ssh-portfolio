package arcade

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

// RenderPlayfield draws the HUD, bordered Braille/ASCII playfield, and state overlays.
func RenderPlayfield(t ui.Theme, e *Engine, canvas *Canvas, termW, termH int, asciiFallback bool) string {
	return renderPlayfield(t, e, canvas, ComputeLayout(termW, termH), asciiFallback, false)
}

type styleAffix struct {
	prefix string
	suffix string
}

func extractAffix(s lipgloss.Style) styleAffix {
	rendered := s.Render("\x01")
	pre, suf, ok := strings.Cut(rendered, "\x01")
	if !ok {
		return styleAffix{}
	}
	return styleAffix{prefix: pre, suffix: suf}
}

func writeStyledRow(b *strings.Builder, canvas *Canvas, cy, fieldCols int, asciiFallback bool, affixes [6]styleAffix) {
	activeLayer := uint8(0)
	inSpan := false
	for cx := 0; cx < fieldCols; cx++ {
		r, layer := canvas.Cell(cx, cy, asciiFallback)
		if r == ' ' {
			if inSpan {
				b.WriteString(affixes[activeLayer].suffix)
				inSpan = false
			}
			b.WriteByte(' ')
			continue
		}
		if int(layer) >= len(affixes) {
			layer = LayerStar
		}
		if !inSpan || layer != activeLayer {
			if inSpan {
				b.WriteString(affixes[activeLayer].suffix)
			}
			b.WriteString(affixes[layer].prefix)
			activeLayer = layer
			inSpan = true
		}
		b.WriteRune(r)
	}
	if inSpan {
		b.WriteString(affixes[activeLayer].suffix)
	}
}

func renderPlayfield(t ui.Theme, e *Engine, canvas *Canvas, lay PlayfieldLayout, asciiFallback, capacityErr bool) string {
	if !lay.CanFit {
		return renderResizeNotice(t, lay)
	}

	termW, termH := lay.TermWidth, lay.TermHeight
	fieldCols := e.Cols
	fieldRows := e.Rows
	if canvas.cols != fieldCols || canvas.rows != fieldRows {
		canvas.Resize(fieldCols, fieldRows)
	}
	canvas.Clear()

	// 1. Stars
	for _, st := range e.Stars {
		canvas.Set(int(math.Round(st.X)), int(math.Round(st.Y)), LayerStar)
	}

	// 2. Asteroids (irregular 7-gon outlines)
	for _, a := range e.Asteroids {
		pts := asteroidVertices(a)
		for i := 0; i < 7; i++ {
			next := (i + 1) % 7
			canvas.DrawLine(pts[i][0], pts[i][1], pts[next][0], pts[next][1], LayerAsteroid)
		}
	}

	// 3. Particles
	for _, pt := range e.Particles {
		canvas.Set(int(math.Round(pt.X)), int(math.Round(pt.Y)), LayerParticle)
	}

	// 4. Projectiles
	for _, pr := range e.Projectiles {
		px := int(math.Round(pr.X))
		py := int(math.Round(pr.Y))
		canvas.Set(px, py, LayerProjectile)
		canvas.Set(px, py+1, LayerProjectile)
	}

	// 5. Spacecraft silhouette (blink softly during post-hit invulnerability)
	if e.Ship.InvulnTicks%4 < 2 {
		sx := int(math.Round(e.Ship.X))
		sy := int(math.Round(e.Ship.Y))
		canvas.DrawLine(sx, sy-4, sx-3, sy+2, LayerShip)
		canvas.DrawLine(sx, sy-4, sx+3, sy+2, LayerShip)
		canvas.DrawLine(sx-3, sy+2, sx+3, sy+2, LayerShip)
		canvas.Set(sx, sy-2, LayerShip)
	}

	var affixes [6]styleAffix
	affixes[LayerStar] = extractAffix(t.MutedText)
	affixes[LayerAsteroid] = extractAffix(t.SecondaryText)
	affixes[LayerParticle] = extractAffix(t.AccentLabel)
	affixes[LayerProjectile] = extractAffix(t.HeroTitle)
	affixes[LayerShip] = affixes[LayerProjectile]

	// Overlay state banner cleanly in the middle row when not actively playing.
	overlayMsg := ""
	switch e.State {
	case StateReady:
		overlayMsg = "ASTEROID FIELD — SPACE / ENTER TO LAUNCH"
	case StatePaused:
		if capacityErr {
			overlayMsg = "PAUSED — ARCADE BUSY · P RETRY · ESC PORTFOLIO"
		} else {
			overlayMsg = "PAUSED — P TO RESUME · ESC PORTFOLIO"
		}
	case StateGameOver:
		overlayMsg = fmt.Sprintf("GAME OVER · SCORE %05d — R RESTART", e.Score)
	}
	midRow := -1
	var overlayLine string
	if overlayMsg != "" && fieldRows >= 3 {
		midRow = fieldRows / 2
		overlayLine = centerOverlayLine(t, overlayMsg, fieldCols)
	}

	// Build HUD + Bordered Box + Footer, centered horizontally.
	boxW := fieldCols + lay.BorderCols
	padLeft := max(0, (termW-boxW)/2)
	margin := strings.Repeat(" ", padLeft)
	rightPad := strings.Repeat(" ", max(0, termW-padLeft-boxW))

	hullStr := strings.Repeat("◆", e.Ship.Hull) + strings.Repeat("◇", InitialHull-e.Ship.Hull)
	hudLeft := t.HeroTitle.Render("ASTEROID FIELD")
	hudRight := t.MutedText.Render("SCORE ") + t.Body.Render(fmt.Sprintf("%05d", e.Score)) +
		t.MutedText.Render("  WAVE ") + t.Body.Render(fmt.Sprintf("%02d", e.Wave)) +
		t.MutedText.Render("  BEST ") + t.Body.Render(fmt.Sprintf("%05d", e.HighScore)) +
		t.MutedText.Render("  HULL ") + t.AccentLabel.Render(hullStr)

	hudLine := ui.PadRight(hudLeft, boxW)
	if ui.DisplayWidth(hudLeft)+2+ui.DisplayWidth(hudRight) <= boxW {
		gap := boxW - ui.DisplayWidth(hudLeft) - ui.DisplayWidth(hudRight)
		hudLine = hudLeft + strings.Repeat(" ", gap) + hudRight
	} else {
		compactHud := t.Body.Render(fmt.Sprintf("%05d", e.Score)) + " " + t.AccentLabel.Render(hullStr)
		if ui.DisplayWidth(hudLeft)+2+ui.DisplayWidth(compactHud) <= boxW {
			gap := boxW - ui.DisplayWidth(hudLeft) - ui.DisplayWidth(compactHud)
			hudLine = hudLeft + strings.Repeat(" ", gap) + compactHud
		}
	}

	hBar := strings.Repeat("─", fieldCols)
	topBorder := t.Separator.Render("┌" + hBar + "┐")
	botBorder := t.Separator.Render("└" + hBar + "┘")
	vBar := t.Separator.Render("│")

	var frame strings.Builder
	frame.Grow(termW * termH * 2)

	linesWritten := 0
	writeLine := func(s string) {
		if linesWritten >= termH {
			return
		}
		if linesWritten > 0 {
			frame.WriteByte('\n')
		}
		frame.WriteString(s)
		linesWritten++
	}

	writeLine(margin + hudLine + rightPad)
	if linesWritten < termH {
		frame.WriteByte('\n')
		frame.WriteString(margin)
		frame.WriteString(topBorder)
		frame.WriteString(rightPad)
		linesWritten++
	}

	for cy := 0; cy < fieldRows && linesWritten < termH; cy++ {
		frame.WriteByte('\n')
		frame.WriteString(margin)
		frame.WriteString(vBar)
		if cy == midRow {
			frame.WriteString(overlayLine)
		} else {
			writeStyledRow(&frame, canvas, cy, fieldCols, asciiFallback, affixes)
		}
		frame.WriteString(vBar)
		frame.WriteString(rightPad)
		linesWritten++
	}

	if linesWritten < termH {
		frame.WriteByte('\n')
		frame.WriteString(margin)
		frame.WriteString(botBorder)
		frame.WriteString(rightPad)
		linesWritten++
	}

	if linesWritten < termH {
		hints := arcadeFooterHints(e.State)
		footer := ui.RenderFooter(t, hints, boxW, "")
		writeLine(margin + footer + rightPad)
	}

	if linesWritten < termH {
		blankLine := strings.Repeat(" ", termW)
		for linesWritten < termH {
			frame.WriteByte('\n')
			frame.WriteString(blankLine)
			linesWritten++
		}
	}
	return frame.String()
}

func centerOverlayLine(t ui.Theme, msg string, width int) string {
	txt := ui.Truncate(" "+msg+" ", width)
	tw := ui.DisplayWidth(txt)
	leftPad := max(0, (width-tw)/2)
	rightPad := max(0, width-leftPad-tw)
	return strings.Repeat(" ", leftPad) + t.RowFocused.Render(txt) + strings.Repeat(" ", rightPad)
}

func arcadeFooterHints(st GameState) []ui.KeyHint {
	switch st {
	case StateReady:
		return []ui.KeyHint{
			{Key: "Space/Enter", Desc: "Launch"},
			{Key: "←/→", Desc: "Move"},
			{Key: "Esc", Desc: "Portfolio"},
		}
	case StatePaused:
		return []ui.KeyHint{
			{Key: "P", Desc: "Resume"},
			{Key: "R", Desc: "Restart"},
			{Key: "Esc", Desc: "Portfolio"},
		}
	case StateGameOver:
		return []ui.KeyHint{
			{Key: "R", Desc: "Restart"},
			{Key: "Esc", Desc: "Portfolio"},
			{Key: "Ctrl+C", Desc: "Quit"},
		}
	default:
		return []ui.KeyHint{
			{Key: "←/→ A/D", Desc: "Move"},
			{Key: "Space", Desc: "Fire"},
			{Key: "P", Desc: "Pause"},
			{Key: "Esc", Desc: "Portfolio"},
		}
	}
}

func renderResizeNotice(t ui.Theme, lay PlayfieldLayout) string {
	w, h := lay.TermWidth, lay.TermHeight
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := []string{
		ui.PadRight(t.HeroTitle.Render("ASTEROID FIELD"), w),
		strings.Repeat(" ", w),
		ui.PadRight(t.SecondaryText.Render(fmt.Sprintf("Terminal too small (%dx%d).", w, h)), w),
		ui.PadRight(t.MutedText.Render(fmt.Sprintf("Resize to >= %dx%d or press Esc.", lay.MinTermWidth, lay.MinTermHeight)), w),
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}
