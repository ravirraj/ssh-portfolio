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
	Guard         *SessionGuard
	ASCIIFallback bool
	CapacityErr   bool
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
	lay := ComputeLayout(w, h)
	return Model{
		Engine: NewEngine(seed, lay.FieldCols, lay.FieldRows),
		Canvas: NewCanvas(lay.FieldCols, lay.FieldRows),
		FPS:    fps,
		Width:  w,
		Height: h,
	}
}

// Layout returns the authoritative playfield layout for the model's current terminal size.
func (m Model) Layout() PlayfieldLayout {
	return ComputeLayout(m.Width, m.Height)
}

func (m Model) canTick() bool {
	return m.Engine.State == StatePlaying && m.Layout().CanFit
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

func (m *Model) startOrResume(reset bool) tea.Cmd {
	if !m.Layout().CanFit {
		return nil
	}
	if m.Guard != nil && !m.Guard.Acquire() {
		m.CapacityErr = true
		return nil
	}
	m.CapacityErr = false
	if reset {
		m.Engine.Reset(true)
	} else {
		m.Engine.State = StatePlaying
	}
	return m.scheduleTick()
}

// Stop cancels any pending ticks, pauses if playing, and releases the admission slot.
func (m *Model) Stop() {
	m.tickSeq++
	m.CapacityErr = false
	if m.Engine.State == StatePlaying {
		m.Engine.State = StatePaused
	}
	if m.Guard != nil {
		m.Guard.Release()
	}
}

// Resize updates terminal dimensions and suspends active gameplay if the terminal becomes undersized.
func (m *Model) Resize(w, h int) tea.Cmd {
	m.Width = w
	m.Height = h
	lay := m.Layout()
	m.Engine.SetDimensions(lay.FieldCols, lay.FieldRows)
	m.Canvas.Resize(lay.FieldCols, lay.FieldRows)
	if !lay.CanFit && m.Engine.State == StatePlaying {
		m.Stop()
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
				return m, m.startOrResume(true)
			}
			m.Engine.Fire()
			return m, nil

		case "enter":
			if m.Engine.State == StateReady {
				return m, m.startOrResume(true)
			}
			return m, nil

		case "p":
			switch m.Engine.State {
			case StatePlaying:
				m.Engine.State = StatePaused
				m.tickSeq++
			case StatePaused:
				return m, m.startOrResume(false)
			}
			return m, nil

		case "r":
			if m.Engine.State == StateGameOver || m.Engine.State == StatePaused {
				return m, m.startOrResume(true)
			}
			return m, nil
		}
	}
	return m, nil
}

// View renders the arcade screen using the shared portfolio theme.
func (m Model) View(t ui.Theme) string {
	return renderPlayfield(t, m.Engine, m.Canvas, m.Layout(), m.ASCIIFallback, m.CapacityErr)
}
