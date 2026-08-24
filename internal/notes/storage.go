package notes

import (
	"bytes"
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

	var ttlLine string
	if ttl > 0 {
		expires := time.Now().Add(ttl).Unix()
		ttlLine = fmt.Sprintf("<!-- expires: %d -->\n", expires)
	}

	var dataToWrite []byte
	if isSecret {
		enc, err := security.Encrypt([]byte(content))
		if err != nil {
			return err
		}
		dataToWrite = append([]byte(ttlLine), enc...)
	} else {
		dataToWrite = []byte(ttlLine + content)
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

	ttlLine, payload := extractTTLAndPayload(data)
	if checkExpired(ttlLine) {
		os.Remove(path)
		return "", os.ErrNotExist
	}

	var contentStr string
	if isSecret {
		dec, err := security.Decrypt(payload)
		if err != nil {
			return "", err
		}
		contentStr = string(dec)

		// Backwards compatibility for old embedded TTL format
		if strings.HasPrefix(contentStr, "<!-- expires: ") {
			oldTTLLine, oldPayload := extractTTLAndPayload([]byte(contentStr))
			if checkExpired(oldTTLLine) {
				os.Remove(path)
				return "", os.ErrNotExist
			}
			contentStr = string(oldPayload)
		}
	} else {
		contentStr = string(payload)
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

		if isExpiredFast(filepath.Join(dir, entry.Name())) {
			continue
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

	path, _, _ := resolveNotePath(name)
	if isExpiredFast(path) {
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
	path, _, err := resolveNotePath(name)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	ttlLine, _ := extractTTLAndPayload(data)

	// Backward compatibility
	if ttlLine == "" {
		content, _ := ReadNote(name)
		if strings.HasPrefix(content, "<!-- expires: ") {
			ttlLine, _ = extractTTLAndPayload([]byte(content))
		}
	}

	if ttlLine != "" {
		parts := strings.Split(ttlLine, " ")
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

func extractTTLAndPayload(data []byte) (string, []byte) {
	if bytes.HasPrefix(data, []byte("<!-- expires: ")) {
		idx := bytes.IndexByte(data, '\n')
		if idx != -1 {
			return string(data[:idx]), data[idx+1:]
		}
	}
	return "", data
}

func checkExpired(ttlLine string) bool {
	if ttlLine == "" {
		return false
	}
	parts := strings.Split(ttlLine, " ")
	if len(parts) >= 3 {
		expStr := strings.TrimSpace(strings.TrimSuffix(parts[2], "-->"))
		if expTime, err := strconv.ParseInt(expStr, 10, 64); err == nil {
			return time.Now().Unix() > expTime
		}
	}
	return false
}

func isExpiredFast(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return true
	}
	ttlLine, _ := extractTTLAndPayload(data)
	if checkExpired(ttlLine) {
		os.Remove(path)
		return true
	}
	return false
}
