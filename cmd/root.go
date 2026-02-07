package cmd

import (
	"os"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "revsys",
	Short: "Lord of the Mysteries Spaced Repetition CLI",
	Long:  `A spaced repetition tool for GATE CSE aspirants, themed around Beyonder pathways.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
