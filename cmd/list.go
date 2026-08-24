package cmd

import (
	"fmt"

	"github.com/aligunesv/remindme/internal/finder"
	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

var interactiveList bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all notes",

	Run: func(cmd *cobra.Command, args []string) {
		names, err := notes.ListNotes()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if len(names) == 0 {
			fmt.Println("No notes found.")
			return
		}

		if interactiveList {
			selected, err := finder.Run(names)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			if selected != "" {
				// Simulate read functionality
				content, err := notes.ReadNote(selected)
				if err != nil {
					fmt.Println("Error reading note:", err)
					return
				}
				fmt.Println(content)
			}
			return
		}

		fmt.Println("Your notes:")
		fmt.Println()

		for _, name := range names {
			fmt.Println("  " + name)
		}
	},
}

func init() {
	listCmd.Flags().BoolVarP(&interactiveList, "interactive", "i", false, "Open interactive fuzzy-finder")
	rootCmd.AddCommand(listCmd)
}
