package notes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Reminder struct {
	Name      string `json:"name"`
	TriggerAt int64  `json:"trigger_at"`
}

func GetRemindersFile() string {
	dir, _ := GetNotesDir()
	return filepath.Join(dir, "reminders.json")
}

func AddReminder(name string, dur time.Duration) error {
	file := GetRemindersFile()
	var rems []Reminder
	data, err := os.ReadFile(file)
	if err == nil {
		json.Unmarshal(data, &rems)
	}

	rems = append(rems, Reminder{
		Name:      name,
		TriggerAt: time.Now().Add(dur).Unix(),
	})

	out, _ := json.Marshal(rems)
	return os.WriteFile(file, out, 0644)
}

func PopDueReminders() ([]Reminder, error) {
	file := GetRemindersFile()
	var rems []Reminder
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, nil // ignore if not exists
	}

	if err := json.Unmarshal(data, &rems); err != nil {
		return nil, nil // ignore
	}

	now := time.Now().Unix()
	var due []Reminder
	var keep []Reminder

	for _, r := range rems {
		if r.TriggerAt <= now {
			due = append(due, r)
		} else {
			keep = append(keep, r)
		}
	}

	if len(due) > 0 {
		out, _ := json.Marshal(keep)
		os.WriteFile(file, out, 0644)
	}
	return due, nil
}

func RemoveReminder(name string) bool {
	file := GetRemindersFile()
	var rems []Reminder
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	json.Unmarshal(data, &rems)

	var keep []Reminder
	found := false
	for _, r := range rems {
		if r.Name == name {
			found = true
		} else {
			keep = append(keep, r)
		}
	}

	if found {
		out, _ := json.Marshal(keep)
		os.WriteFile(file, out, 0644)
	}
	return found
}
