// This file defines and runs prepDeck's styled terminal UI.
package tui

import (
	"context"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// model holds the terminal interface's animated component state.
type model struct {
	spinner spinner.Model
}

// Run opens the prepDeck terminal UI until the user quits.
func Run(ctx context.Context) error {
	m := model{spinner: spinner.New(spinner.WithSpinner(spinner.Dot))}
	_, err := tea.NewProgram(m, tea.WithContext(ctx)).Run()
	return err
}

// Init starts the spinner's animation ticks.
func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles quit keys and advances the spinner when messages arrive.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

// View renders the application title, spinner, and keyboard instructions.
func (m model) View() tea.View {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
	return tea.NewView(title.Render("prepDeck") + "\n\n" +
		m.spinner.View() + " Ready to prepare.\n\nPress q, esc, or ctrl+c to quit.\n")
}
