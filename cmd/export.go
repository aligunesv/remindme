package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aligunesv/remindme/internal/notes"
	"github.com/spf13/cobra"
)

type ExportData struct {
	ExportedAt string            `json:"exported_at"`
	Notes      map[string]string `json:"notes"`
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export all non-secret notes to a JSON file",
	Run: func(cmd *cobra.Command, args []string) {
		allNotes, err := notes.ListNotes()
		if err != nil {
			fmt.Println("Error listing notes:", err)
			return
		}

		data := ExportData{
			ExportedAt: time.Now().Format(time.RFC3339),
			Notes:      make(map[string]string),
		}

		for _, name := range allNotes {
			if strings.HasPrefix(name, "🔐 ") {
				continue
			}

			content, err := notes.ReadNote(name)
			if err != nil {
				continue
			}

			data.Notes[name] = content
		}

		outFileName := fmt.Sprintf("remindme_export_%s.json", time.Now().Format("20060102_150405"))
		jsonData, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			fmt.Println("Error encoding JSON:", err)
			return
		}

		err = os.WriteFile(outFileName, jsonData, 0644)
		if err != nil {
			fmt.Println("Error writing export file:", err)
			return
		}

		fmt.Printf("Successfully exported %d notes to %s\n", len(data.Notes), outFileName)
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
}
