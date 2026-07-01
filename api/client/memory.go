package client

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type MemoryEntry struct {
	Summary   string    `json:"summary"`
	Timestamp time.Time `json:"timestamp"`
}

var MemoryFile = func() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, ".chatgpt-cli-memory.json")
}()

func SaveMemories(summary string) {
	entries := LoadMemories()
	entries = append(entries, MemoryEntry{
		Summary:   summary,
		Timestamp: time.Now(),
	})
	if len(entries) > 20 {
		entries = entries[len(entries)-20:]
	}
	data, _ := json.MarshalIndent(entries, "", "  ")
	os.WriteFile(MemoryFile, data, 0644)
}

func LoadMemories() []MemoryEntry {
	data, err := os.ReadFile(MemoryFile)
	if err != nil {
		return nil
	}
	var entries []MemoryEntry
	json.Unmarshal(data, &entries)
	return entries
}

func BuildMemoryContext() string {
	entries := LoadMemories()
	if len(entries) == 0 {
		return ""
	}
	ctx := "\n\n[Prior conversation memories]:"
	for i, e := range entries {
		ctx += "\n" + e.Summary
		if i >= 9 {
			break
		}
	}
	return ctx
}
