package cmd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/vihaan404/revsys/internal/storage"

	"github.com/vihaan404/revsys/internal/core"

	"github.com/spf13/cobra"
)

var grimoireCmd = &cobra.Command{
	Use:   "grimoire",
	Short: "List all topics grouped by Sequence",
	Run: func(cmd *cobra.Command, args []string) {
		repo, err := storage.NewJSONRepository()
		if err != nil {
			fmt.Println(err)
			return
		}
		service := core.NewService(repo)

		list, err := service.ListAll()
		if err != nil {
			fmt.Println(err)
			return
		}

		// Group by Sequence
		grouped := make(map[int][]core.Beyonder)
		for _, b := range list {
			grouped[b.Sequence] = append(grouped[b.Sequence], b)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

		// Sort keys (Sequence 9 down to 0)
		sequences := []int{}
		for k := range grouped {
			sequences = append(sequences, k)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(sequences)))

		for _, seq := range sequences {
			fmt.Printf("\n--- Sequence %d ---\n", seq)
			fmt.Fprintln(w, "TOPIC\tTAG\tSTATUS\tNEXT REVIEW")
			for _, b := range grouped[seq] {
				status := "Stable"
				if b.IsCorrupted() {
					status = "CORRUPTED"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", b.Topic, b.Tag, status, b.NextReview.Format("2006-01-02 15:04"))
			}
			w.Flush()
		}
	},
}

func init() {
	rootCmd.AddCommand(grimoireCmd)
}
