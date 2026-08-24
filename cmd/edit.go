package cmd

import (
	"fmt"

	"github.com/aligunesv/remindme/internal/editor"
	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [name]",
	Short: "Edit an existing note",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		content, err := notes.ReadNote(name)
		if err != nil {
			fmt.Println("Note not found:", name)
			return
		}

		isSecret, err := notes.GetNoteInfo(name)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		updatedContent, saved, err := editor.Run(name, content)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if !saved {
			fmt.Println("Cancelled.")
			return
		}

		remainingTTL, _ := notes.GetRemainingTTL(name)
		err = notes.SaveNote(name, updatedContent, isSecret, remainingTTL)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Note updated:", name)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
