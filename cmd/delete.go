package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

var deleteAll bool

var deleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a note",
	Args:  cobra.MaximumNArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		if deleteAll {
			fmt.Print("Delete ALL notes? This action cannot be undone. [y/N] ")
			reader := bufio.NewReader(os.Stdin)
			answer, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Cancelled.")
				return
			}

			err = notes.DeleteAllNotes()
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("All notes have been deleted.")
			}
			return
		}

		if len(args) == 0 {
			fmt.Println("Please provide a note name or use --all")
			return
		}

		name := args[0]

		exists, err := notes.NoteExists(name)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if !exists {
			fmt.Println("Note not found:", name)
			return
		}

		fmt.Printf("Delete note %q? [y/N] ", name)

		reader := bufio.NewReader(os.Stdin)
		answer, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		answer = strings.TrimSpace(strings.ToLower(answer))

		if answer != "y" && answer != "yes" {
			fmt.Println("Cancelled.")
			return
		}

		err = notes.DeleteNote(name)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Note deleted:", name)
	},
}

func init() {
	deleteCmd.Flags().BoolVarP(&deleteAll, "all", "a", false, "Delete all notes")
	rootCmd.AddCommand(deleteCmd)
}
