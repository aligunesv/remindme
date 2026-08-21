package cmd

import (
	"time"

	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"
)

var remindDuration string
var remindMsg string

var daemonCmd = &cobra.Command{
	Use:    "_daemon",
	Hidden: true, // hide from user
	Run: func(cmd *cobra.Command, args []string) {
		dur, err := time.ParseDuration(remindDuration)
		if err != nil {
			return
		}

		time.Sleep(dur)

		_ = beeep.Notify("remindme", remindMsg, "")
	},
}

func init() {
	daemonCmd.Flags().StringVar(&remindDuration, "remind", "", "duration")
	daemonCmd.Flags().StringVar(&remindMsg, "msg", "", "message")

	rootCmd.AddCommand(daemonCmd)
}
