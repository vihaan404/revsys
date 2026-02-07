package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.Quitting = true
			return m, tea.Quit

		case "k", "up":
			if m.Cursor > 0 {
				m.Cursor--
			}

		case "j", "down":
			if m.Cursor < len(m.Items)-1 {
				m.Cursor++
			}

		case "enter":
			if len(m.Items) == 0 {
				return m, nil
			}

			// Digest the item
			selected := m.Items[m.Cursor]
			err := m.Service.Digest(selected.ID)
			if err != nil {
				m.Message = "Error digesting: " + err.Error()
				return m, nil
			}

			// Refresh list (remove digested item from view)
			// In a real app we might fetch again, here we slice it out for speed
			m.Items = append(m.Items[:m.Cursor], m.Items[m.Cursor+1:]...)
			if m.Cursor >= len(m.Items) && len(m.Items) > 0 {
				m.Cursor = len(m.Items) - 1
			}
			m.Message = "Digested " + selected.Topic
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.Quitting {
		return "Meditation complete.\n"
	}

	s := "\n  --- Meditation State ---\n\n"

	if len(m.Items) == 0 {
		s += "  The madness has subsided. No corruption detected.\n\n"
		s += styleDim.Render("  (Press 'q' to exit)")
		return s
	}

	for i, item := range m.Items {
		s += renderItem(item, m.Cursor == i) + "\n"
	}

	s += "\n" + styleDim.Render("  j/k: navigate • enter: digest • q: quit")
	if m.Message != "" {
		s += "\n  " + lipgloss.NewStyle().Foreground(colorGold).Render(m.Message)
	}

	return s
}
