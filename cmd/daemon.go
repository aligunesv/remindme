package cmd

import (
	"fmt"
	"time"

	"github.com/aligunesv/remindme/internal/notes"
	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"
)

var remindDuration string
var noteName string

var daemonCmd = &cobra.Command{
	Use:    "_daemon",
	Hidden: true,
	Run: func(cmd *cobra.Command, args []string) {
		dur, err := time.ParseDuration(remindDuration)
		if err != nil {
			return
		}

		time.Sleep(dur)

		if !notes.RemoveReminder(noteName) {
			// Reminder was already popped by CLI or deleted
			return
		}

		content, err := notes.ReadNote(noteName)
		if err != nil {
			// Note was deleted or expired -> don't notify!
			return
		}

		snippet := content
		if len(snippet) > 150 {
			snippet = snippet[:147] + "..."
		}

		_ = beeep.Notify(fmt.Sprintf("remindme: %s", noteName), snippet, "")
	},
}

func init() {
	daemonCmd.Flags().StringVar(&remindDuration, "remind", "", "duration")
	daemonCmd.Flags().StringVar(&noteName, "name", "", "note name")

	rootCmd.AddCommand(daemonCmd)
}
