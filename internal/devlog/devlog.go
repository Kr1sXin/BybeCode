package devlog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type DevLog struct {
	Dir string
}

func NewDevLog(dir string) *DevLog {
	os.MkdirAll(dir, 0755)
	return &DevLog{Dir: dir}
}

func (d *DevLog) Write(entry types.MemoryEntry) error {
	if entry.ID == "" {
		entry.ID = fmt.Sprintf("mem-%d", time.Now().UnixNano())
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	entry.ModifiedAt = time.Now()

	path := filepath.Join(d.Dir, entry.ID+".json")
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (d *DevLog) Query(category types.MemoryType, tags []string) ([]types.MemoryEntry, error) {
	entries, err := os.ReadDir(d.Dir)
	if err != nil {
		return nil, err
	}

	var results []types.MemoryEntry
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(d.Dir, e.Name()))
		if err != nil {
			continue
		}
		var entry types.MemoryEntry
		if json.Unmarshal(data, &entry) != nil {
			continue
		}
		if category != "" && entry.Type != category {
			continue
		}
		if len(tags) > 0 && !containsAny(entry.Tags, tags) {
			continue
		}
		results = append(results, entry)
	}
	return results, nil
}

func containsAny(source, filter []string) bool {
	for _, s := range source {
		for _, f := range filter {
			if s == f {
				return true
			}
		}
	}
	return false
}
