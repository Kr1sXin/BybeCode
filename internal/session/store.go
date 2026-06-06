package session

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type Store struct {
	Dir string
}

func NewStore(dir string) *Store {
	os.MkdirAll(dir, 0755)
	return &Store{Dir: dir}
}

func (s *Store) Save(sessionID string, messages []types.Message, configSnapshot map[string]any, toolHash string, fileCache map[string]types.FileState) (string, error) {
	data := types.SessionData{
		SessionID:           sessionID,
		Messages:            messages,
		AgentConfigSnapshot: configSnapshot,
		ToolSchemaHash:      toolHash,
		FileStateCache:      fileCache,
		Stats: types.SessionStats{
			TotalSteps:   len(messages),
			TotalTokens:  countTokens(messages),
			StartedAt:    time.Now(),
			LastActiveAt: time.Now(),
		},
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal session: %w", err)
	}

	path := filepath.Join(s.Dir, sessionID+".json")
	tmpPath := path + ".tmp"

	if err := os.WriteFile(tmpPath, jsonData, 0644); err != nil {
		return "", fmt.Errorf("write session: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("finalize session: %w", err)
	}

	return path, nil
}

type ConsistencyResult struct {
	Warnings []string
}

func (s *Store) Load(path string, checkConsistency bool, currentModel string, currentMaxSteps int, currentToolHash string) (*types.SessionData, *ConsistencyResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read session file: %w", err)
	}

	var session types.SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, nil, fmt.Errorf("unmarshal session: %w", err)
	}

	if !checkConsistency {
		return &session, nil, nil
	}

	result := &ConsistencyResult{}
	savedModel, _ := session.AgentConfigSnapshot["model"].(string)
	if savedModel != "" && savedModel != currentModel {
		result.Warnings = append(result.Warnings, fmt.Sprintf("模型变化: %s → %s", savedModel, currentModel))
	}

	savedSteps, _ := session.AgentConfigSnapshot["max_steps"].(float64)
	if savedSteps > 0 && int(savedSteps) != currentMaxSteps {
		result.Warnings = append(result.Warnings, fmt.Sprintf("步数限制变化: %.0f → %d", savedSteps, currentMaxSteps))
	}

	if session.ToolSchemaHash != "" && session.ToolSchemaHash != currentToolHash {
		result.Warnings = append(result.Warnings, "工具定义已变化")
	}

	return &session, result, nil
}

func ComputeToolHash(tools []types.Tool) string {
	h := sha256.New()
	for _, t := range tools {
		h.Write([]byte(t.Name()))
		for _, p := range t.Parameters() {
			h.Write([]byte(p.Name))
			h.Write([]byte(p.Type))
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func countTokens(messages []types.Message) int {
	total := 0
	for _, m := range messages {
		if m.TokenCount > 0 {
			total += m.TokenCount
		} else {
			total += len([]rune(m.Content)) / 4
		}
	}
	return total
}
