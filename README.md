# remindme

Type less. Remember more.

`remindme` is a small, fast, and composable Unix-style terminal memory and reminder tool. It allows you to quickly capture, manage, and search your notes directly from the command line without leaving your terminal workflow.

## Features

- **Quick Capture:** Create and edit notes instantly from the terminal.
- **Built-in Editor:** Fullscreen terminal editor with simple save and cancel mechanics.
- **Fast Insert:** Add notes in a single line without opening the editor (`-f`).
- **Search & Filter:** Search note contents with snippets.
- **Secret Notes:** AES-256-GCM encryption with cross-platform native Keychain support (`-s`).
- **Time To Live (TTL):** Self-destructing temporary notes (`-t`).
- **Reminders:** Scheduled cross-platform system notifications (`-r`).
- **Stdin/Pipe Support:** Unix-friendly piping (e.g., `echo "todo" | remindme insert -f todo`).
- **Shell Completion:** Autocompletion for Bash, Zsh, and Fish natively supported.
- **Export:** Export non-secret notes to a JSON file.

## Installation

### Homebrew (macOS/Linux)
```bash
brew tap aligunesv/tap
brew install remindme
```

### Go (Windows/macOS/Linux)
```bash
go install github.com/aligunesv/remindme@latest
```

## Usage

Create a new note:
```bash
remindme insert <name>
```

Fast insert directly from CLI:
```bash
remindme insert -f <name>
```

Pipe from Stdin:
```bash
echo "deploy prod" | remindme insert -f <name>
```

Secret Note (Encrypted):
```bash
remindme insert -s <name>
```

Time to Live (Auto-delete after 30m):
```bash
remindme insert -t 30m <name>
```

Reminders (System Notification after 1h):
```bash
remindme insert -r 1h <name>
```

Combine them all:
```bash
echo "password123" | remindme insert -s -t 1d -r 1h <name>
```

Edit an existing note:
```bash
remindme edit <name>
```

Delete a note (use `-a` to delete all notes):
```bash
remindme delete <name>
```

List all notes:
```bash
remindme list
```

Search across notes (Secret notes are excluded from search):
```bash
remindme search <query>
```

Export notes to JSON:
```bash
remindme export
```

## Shell Completion

To load completions:

**Bash:**
```bash
source <(remindme completion bash)
```

**Zsh:**
```bash
source <(remindme completion zsh)
```
