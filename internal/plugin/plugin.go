package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type PluginMeta struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
}

type Plugin struct {
	Meta PluginMeta
	Dir  string
}

type Manager struct {
	Dir     string
	Blocked []string
	plugins map[string]*Plugin
}

func NewManager(dir string, blocked []string) *Manager {
	return &Manager{
		Dir:     dir,
		Blocked: blocked,
		plugins: make(map[string]*Plugin),
	}
}

func (m *Manager) Scan() error {
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return nil
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		pluginDir := filepath.Join(m.Dir, e.Name())
		metaPath := filepath.Join(pluginDir, "plugin.json")

		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}

		var meta PluginMeta
		if json.Unmarshal(data, &meta) != nil {
			continue
		}

		if m.isBlocked(meta.Name) {
			continue
		}

		m.plugins[meta.Name] = &Plugin{
			Meta: meta,
			Dir:  pluginDir,
		}
	}

	return nil
}

func (m *Manager) isBlocked(name string) bool {
	for _, b := range m.Blocked {
		if b == name {
			return true
		}
	}
	return false
}

func (m *Manager) List() []*Plugin {
	result := make([]*Plugin, 0, len(m.plugins))
	for _, p := range m.plugins {
		result = append(result, p)
	}
	return result
}

func (m *Manager) Get(name string) (*Plugin, error) {
	p, ok := m.plugins[name]
	if !ok {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	return p, nil
}

func (m *Manager) GetCommands(pluginName string) ([]string, error) {
	p, err := m.Get(pluginName)
	if err != nil {
		return nil, err
	}

	cmdDir := filepath.Join(p.Dir, "commands")
	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		return nil, nil
	}

	var commands []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".md" {
			commands = append(commands, e.Name())
		}
	}
	return commands, nil
}
