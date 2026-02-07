package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vihaan404/revsys/internal/core"
	"github.com/vihaan404/revsys/internal/storage"
)

var tagFlag string

var summonCmd = &cobra.Command{
	Use:   "summon [topic]",
	Short: "Create a new Beyonder topic (Seq 9)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repo, err := storage.NewJSONRepository()
		if err != nil {
			fmt.Printf("Error accessing grimoire: %v\n", err)
			return
		}
		service := core.NewService(repo)

		topic := args[0]
		if err := service.Summon(topic, tagFlag); err != nil {
			fmt.Printf("Failed to summon: %v\n", err)
			return
		}

		fmt.Printf("✨ Summoned '%s' [%s] at Sequence 9.\n", topic, tagFlag)
	},
}

func init() {
	summonCmd.Flags().StringVarP(&tagFlag, "tag", "t", "General", "Tag for the topic (e.g., OS, CN)")
	rootCmd.AddCommand(summonCmd)
}
