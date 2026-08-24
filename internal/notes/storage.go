package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/aligunesv/remindme/internal/security"
)

func GetNotesDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	notesDir := filepath.Join(home, ".remindme")

	err = os.MkdirAll(notesDir, 0755)
	if err != nil {
		return "", err
	}

	return notesDir, nil
}

func validateName(name string) error {
	if strings.Contains(name, "/") || strings.Contains(name, "\\") || name == ".." || name == "." {
		return fmt.Errorf("invalid note name: cannot contain path separators")
	}
	return nil
}

func resolveNotePath(name string) (string, bool, error) {
	if err := validateName(name); err != nil {
		return "", false, err
	}

	dir, err := GetNotesDir()
	if err != nil {
		return "", false, err
	}

	mdPath := filepath.Join(dir, name+".md")
	if _, err := os.Stat(mdPath); err == nil {
		return mdPath, false, nil
	}

	secPath := filepath.Join(dir, name+".secret")
	if _, err := os.Stat(secPath); err == nil {
		return secPath, true, nil
	}

	return mdPath, false, os.ErrNotExist // Default to mdPath for new notes
}

func parseAndCheckTTL(path string, content string) (string, bool) {
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "<!-- expires: ") {
		parts := strings.Split(lines[0], " ")
		if len(parts) >= 3 {
			expStr := strings.TrimSuffix(parts[2], "-->")
			expStr = strings.TrimSpace(expStr)
			if expTime, err := strconv.ParseInt(expStr, 10, 64); err == nil {
				if time.Now().Unix() > expTime {
					os.Remove(path)
					return "", true
				}
			}
		}
		return strings.Join(lines[1:], "\n"), false
	}
	return content, false
}

func SaveNote(name string, content string, isSecret bool, ttl time.Duration) error {
	if err := validateName(name); err != nil {
		return err
	}

	dir, err := GetNotesDir()
	if err != nil {
		return err
	}

	mdPath := filepath.Join(dir, name+".md")
	secPath := filepath.Join(dir, name+".secret")
	os.Remove(mdPath)
	os.Remove(secPath)

	var path string
	if isSecret {
		path = secPath
	} else {
		path = mdPath
	}

	finalContent := content
	if ttl > 0 {
		expires := time.Now().Add(ttl).Unix()
		ttlLine := fmt.Sprintf("<!-- expires: %d -->\n", expires)
		finalContent = ttlLine + content
	}

	var dataToWrite []byte
	if isSecret {
		enc, err := security.Encrypt([]byte(finalContent))
		if err != nil {
			return err
		}
		dataToWrite = enc
	} else {
		dataToWrite = []byte(finalContent)
	}

	return os.WriteFile(path, dataToWrite, 0644)
}

func ReadNote(name string) (string, error) {
	path, isSecret, err := resolveNotePath(name)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var contentStr string
	if isSecret {
		dec, err := security.Decrypt(data)
		if err != nil {
			return "", err
		}
		contentStr = string(dec)
	} else {
		contentStr = string(data)
	}

	contentStr, expired := parseAndCheckTTL(path, contentStr)
	if expired {
		return "", os.ErrNotExist
	}

	return contentStr, nil
}

func ListNotes() ([]string, error) {
	dir, err := GetNotesDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var names []string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		isSecret := filepath.Ext(entry.Name()) == ".secret"
		isMd := filepath.Ext(entry.Name()) == ".md"

		if !isSecret && !isMd {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))

		_, err := ReadNote(name)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
		}

		if isSecret {
			names = append(names, "🔐 "+name)
		} else {
			names = append(names, name)
		}
	}

	return names, nil
}

func NoteExists(name string) (bool, error) {
	_, _, err := resolveNotePath(name)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	_, readErr := ReadNote(name)
	if readErr != nil && os.IsNotExist(readErr) {
		return false, nil
	}

	return true, nil
}

type SearchResult struct {
	Name    string
	Snippet []string
}

func SearchNotes(query string) ([]SearchResult, error) {
	dir, err := GetNotesDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	query = strings.ToLower(strings.TrimSpace(query))

	var results []SearchResult

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if filepath.Ext(entry.Name()) == ".secret" {
			continue
		}

		if filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".md")

		content, err := ReadNote(name)
		if err != nil {
			continue
		}

		nameMatches := strings.Contains(strings.ToLower(name), query)
		lines := strings.Split(content, "\n")
		var snippets []string

		for _, line := range lines {
			if strings.Contains(strings.ToLower(line), query) {
				line = strings.TrimSpace(line)
				if line != "" {
					snippets = append(snippets, line)
				}
			}
		}

		if nameMatches || len(snippets) > 0 {
			results = append(results, SearchResult{
				Name:    name,
				Snippet: snippets,
			})
		}
	}

	return results, nil
}

func DeleteNote(name string) error {
	path, _, err := resolveNotePath(name)
	if err != nil {
		return err
	}

	return os.Remove(path)
}

func GetNoteInfo(name string) (isSecret bool, err error) {
	_, isSec, err := resolveNotePath(name)
	return isSec, err
}

func DeleteAllNotes() error {
	dir, err := GetNotesDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) == ".md" || filepath.Ext(entry.Name()) == ".secret" {
			os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	return nil
}

func GetRemainingTTL(name string) (time.Duration, error) {
	path, isSecret, err := resolveNotePath(name)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var contentStr string
	if isSecret {
		dec, err := security.Decrypt(data)
		if err != nil {
			return 0, err
		}
		contentStr = string(dec)
	} else {
		contentStr = string(data)
	}

	lines := strings.Split(contentStr, "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "<!-- expires: ") {
		parts := strings.Split(lines[0], " ")
		if len(parts) >= 3 {
			expStr := strings.TrimSpace(strings.TrimSuffix(parts[2], "-->"))
			if expTime, err := strconv.ParseInt(expStr, 10, 64); err == nil {
				rem := time.Unix(expTime, 0).Sub(time.Now())
				if rem > 0 {
					return rem, nil
				}
			}
		}
	}
	return 0, nil
}
