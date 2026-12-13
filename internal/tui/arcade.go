package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
)

func (m *Model) enterArcade() {
	if !m.arcadeInitialized {
		m.arcade = arcade.NewModel(m.arcadeSeed, m.width, m.height, arcade.DefaultFPS)
		m.arcade.Guard = m.arcadeGuard
		m.arcade.ASCIIFallback = m.colorProfile <= colorprofile.ASCII
		m.arcadeInitialized = true
	} else {
		m.arcade.Guard = m.arcadeGuard
		m.arcade.ASCIIFallback = m.colorProfile <= colorprofile.ASCII
		m.arcade.Engine.Reset(false)
		_ = m.arcade.Resize(m.width, m.height)
	}
	m.screen = ScreenArcade
}

func (m *Model) exitArcade() {
	if m.arcadeInitialized {
		m.arcade.Stop()
	}
	if m.arcadeGuard != nil {
		m.arcadeGuard.Release()
	}
	m.screen = ScreenPortfolio
}

func (m Model) updateArcade(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.arcade, cmd = m.arcade.Update(msg)
	return m, cmd
}
