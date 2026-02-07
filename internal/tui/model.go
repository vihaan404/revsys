package tui

import (
	"github.com/vihaan404/revsys/internal/core"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	Service  *core.RevSysService
	Items    []core.Beyonder
	Cursor   int
	Message  string
	Quitting bool
}

func NewModel(service *core.RevSysService) (Model, error) {
	items, err := service.GetCorrupted() // Default to meditate mode (only corrupted)
	if err != nil {
		return Model{}, err
	}
	return Model{
		Service: service,
		Items:   items,
		Cursor:  0,
	}, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}
