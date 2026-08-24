package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/aligunesv/remindme/internal/editor"
	"github.com/aligunesv/remindme/internal/notes"
	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "remindme [name]",
	Short: "A simple terminal-based personal memory",
	Long: `remindme is a small, fast, and composable Unix-style terminal memory and reminder tool.

Core Commands:
  remindme insert <name>    Create a new note
  remindme <name>           Read an existing note
  remindme edit <name>      Edit an existing note
  remindme list             List all notes
  remindme search <query>   Search in notes
  remindme export           Export non-secret notes to JSON

Features (during insert):
  -f, --fast                Insert quickly from CLI prompt or via Stdin
  -s, --secret              Encrypt note with AES-256-GCM (macOS Keychain)
  -t, --ttl <dur>           Time-to-Live (e.g. 30m, 1h). Note self-destructs.
  -r, --remind <dur>        Send macOS notification after duration.
      --timestamp           Append timestamp to the note.

Examples:
  echo "deploy prod" | remindme insert -f todo
  remindme insert -s -t 1h secret_temp
  remindme insert -r 30m myreminder`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Check for past-due persistent reminders
		due, _ := notes.PopDueReminders()
		for _, r := range due {
			content, err := notes.ReadNote(r.Name)
			if err == nil {
				snippet := content
				if len(snippet) > 150 {
					snippet = snippet[:147] + "..."
				}
				_ = beeep.Notify("remindme (missed): "+r.Name, snippet, "")
			}
		}
	},
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Welcome to remindme!")
			return
		}

		name := args[0]

		content, err := notes.ReadNote(name)
		if err != nil {
			fmt.Println("Note not found:", name)
			return
		}

		fmt.Println()
		fmt.Println(content)
		fmt.Println()
	},
}

var (
	fastInsert    bool
	secretNote    bool
	timestampFlag bool
	ttlFlag       string
	remindFlag    string
)

var insertCmd = &cobra.Command{
	Use:   "insert [name]",
	Short: "Create a new note",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		exists, err := notes.NoteExists(name)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if exists {
			fmt.Printf("Note %q already exists.\n\n", name)
			fmt.Printf("Use:\n  remindme edit %s\n", name)
			return
		}

		var content string
		var saved bool

		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			scanner := bufio.NewScanner(os.Stdin)
			var lines []string
			for scanner.Scan() {
				lines = append(lines, scanner.Text())
			}
			content = strings.Join(lines, "\n")
			saved = true
		} else if fastInsert {
			fmt.Print("Note:\n> ")
			reader := bufio.NewReader(os.Stdin)
			content, err = reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			content = strings.TrimSpace(content)
			saved = true
		} else {
			content, saved, err = editor.Run(name, "")
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
		}

		if !saved {
			fmt.Println("Cancelled.")
			return
		}

		var ttl time.Duration
		if ttlFlag != "" {
			ttl, err = time.ParseDuration(ttlFlag)
			if err != nil {
				fmt.Println("Invalid TTL format:", err)
				return
			}
		}

		if timestampFlag {
			ts := time.Now().Format("2006-01-02 15:04:05")
			content = fmt.Sprintf("%s\n\n---\n*Created: %s*", content, ts)
		}

		err = notes.SaveNote(name, content, secretNote, ttl)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if remindFlag != "" {
			dur, err := time.ParseDuration(remindFlag)
			if err != nil {
				fmt.Println("Invalid remind duration format:", err)
			} else {
				notes.AddReminder(name, dur)
				exePath, _ := os.Executable()
				daemonCmd := exec.Command(exePath, "_daemon", "--remind", remindFlag, "--name", name)
				daemonCmd.Start()
			}
		}

		fmt.Println("Note saved:", name)
	},
}

func init() {
	insertCmd.Flags().BoolVarP(&fastInsert, "fast", "f", false, "Create a note without opening the editor")
	insertCmd.Flags().BoolVarP(&secretNote, "secret", "s", false, "Encrypt note with AES-256-GCM")
	insertCmd.Flags().BoolVar(&timestampFlag, "timestamp", false, "Append current timestamp to the note")
	insertCmd.Flags().StringVarP(&ttlFlag, "ttl", "t", "", "Time to live (e.g. 30m, 1h)")
	insertCmd.Flags().StringVarP(&remindFlag, "remind", "r", "", "Remind after duration (e.g. 30m)")

	rootCmd.AddCommand(insertCmd)
}

func Execute() error {
	return rootCmd.Execute()
}
