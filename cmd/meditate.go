package cmd

import (
	"fmt"

	"github.com/vihaan404/revsys/internal/core"
	"github.com/vihaan404/revsys/internal/storage"
	"github.com/vihaan404/revsys/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var meditateCmd = &cobra.Command{
	Use:   "meditate",
	Short: "Enter the TUI to review corrupted topics",
	Run: func(cmd *cobra.Command, args []string) {
		repo, err := storage.NewJSONRepository()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		service := core.NewService(repo)

		model, err := tui.NewModel(service)
		if err != nil {
			fmt.Printf("Error initializing model: %v\n", err)
			return
		}

		p := tea.NewProgram(model)
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error during meditation: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(meditateCmd)
}
