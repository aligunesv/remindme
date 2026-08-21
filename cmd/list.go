package cmd

import (
	"fmt"

	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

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

		fmt.Println("Your notes:")
		fmt.Println()

		for _, name := range names {
			fmt.Println("  " + name)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
