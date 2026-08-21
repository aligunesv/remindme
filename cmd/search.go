package cmd

import (
	"fmt"
	"strings"

	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search notes",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		query := strings.TrimSpace(args[0])

		results, err := notes.SearchNotes(query)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if len(results) == 0 {
			fmt.Printf("No notes found for %q.\n", query)
			return
		}

		fmt.Printf("Found %d note", len(results))

		if len(results) != 1 {
			fmt.Print("s")
		}

		fmt.Println(":")
		fmt.Println()

		for _, result := range results {
			fmt.Println("  " + result.Name)

			if len(result.Snippet) > 0 {
				fmt.Println("  ─────────────────────────")

				for _, line := range result.Snippet {
					fmt.Println("  " + line)
				}
			}

			fmt.Println()
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
