package arcade

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ravirraj/tui-portfolio/internal/ui"
)

const (
	DefaultFPS = 15
	MinFPS     = 10
	MaxFPS     = 20
)

// ExitMsg signals the parent portfolio model to return to ScreenPortfolio.
type ExitMsg struct{}

type tickMsg struct {
	seq uint64
}

// Model wraps the Asteroid Field engine and Braille canvas for Bubble Tea v2.
type Model struct {
	Engine        *Engine
	Canvas        *Canvas
	ASCIIFallback bool
	FPS           int
	Width         int
	Height        int
	tickSeq       uint64
}

// NewModel creates an independent per-session Asteroid Field Bubble Tea sub-model.
func NewModel(seed int64, w, h, fps int) Model {
	if fps < MinFPS {
		fps = DefaultFPS
	} else if fps > MaxFPS {
		fps = MaxFPS
	}
	cols, rows := fieldSizeForTerminal(w, h)
	return Model{
		Engine: NewEngine(seed, cols, rows),
		Canvas: NewCanvas(cols, rows),
		FPS:    fps,
		Width:  w,
		Height: h,
	}
}

func fieldSizeForTerminal(w, h int) (int, int) {
	cols := ui.Clamp(w-6, MinFieldCols, MaxFieldCols)
	rows := ui.Clamp(h-6, MinFieldRows, MaxFieldRows)
	return cols, rows
}

func (m Model) canTick() bool {
	return m.Engine.State == StatePlaying &&
		m.Width >= MinFieldCols+2 &&
		m.Height >= MinFieldRows+5
}

func (m *Model) scheduleTick() tea.Cmd {
	if !m.canTick() {
		return nil
	}
	m.tickSeq++
	seq := m.tickSeq
	interval := time.Second / time.Duration(m.FPS)
	return tea.Tick(interval, func(time.Time) tea.Msg {
		return tickMsg{seq: seq}
	})
}

// Stop cancels any pending ticks by advancing tickSeq and pausing if playing.
func (m *Model) Stop() {
	m.tickSeq++
	if m.Engine.State == StatePlaying {
		m.Engine.State = StatePaused
	}
}

// Resize updates terminal dimensions and suspends ticks if terminal becomes too small.
func (m *Model) Resize(w, h int) tea.Cmd {
	m.Width = w
	m.Height = h
	cols, rows := fieldSizeForTerminal(w, h)
	m.Engine.SetDimensions(cols, rows)
	m.Canvas.Resize(cols, rows)
	if !m.canTick() {
		m.tickSeq++
		return nil
	}
	return nil
}

// Update handles arcade input and tick messages.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if msg.seq != m.tickSeq || !m.canTick() {
			return m, nil
		}
		m.Engine.Step()
		return m, m.scheduleTick()

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.Stop()
			return m, func() tea.Msg { return ExitMsg{} }

		case "left", "a":
			m.Engine.MoveShip(-1)
			return m, nil

		case "right", "d":
			m.Engine.MoveShip(1)
			return m, nil

		case "space":
			if m.Engine.State == StateReady {
				m.Engine.Reset(true)
				return m, m.scheduleTick()
			}
			m.Engine.Fire()
			return m, nil

		case "enter":
			if m.Engine.State == StateReady {
				m.Engine.Reset(true)
				return m, m.scheduleTick()
			}
			return m, nil

		case "p":
			switch m.Engine.State {
			case StatePlaying:
				m.Engine.State = StatePaused
				m.tickSeq++
			case StatePaused:
				m.Engine.State = StatePlaying
				return m, m.scheduleTick()
			}
			return m, nil

		case "r":
			if m.Engine.State == StateGameOver || m.Engine.State == StatePaused {
				m.Engine.Reset(true)
				return m, m.scheduleTick()
			}
			return m, nil
		}
	}
	return m, nil
}

// View renders the arcade screen using the shared portfolio theme.
func (m Model) View(t ui.Theme) string {
	return RenderPlayfield(t, m.Engine, m.Canvas, m.Width, m.Height, m.ASCIIFallback)
}
