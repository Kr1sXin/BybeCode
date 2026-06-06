package skills

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type SkillMeta struct {
	Name        string
	Description string
	Path        string
}

type Loader struct {
	mu     sync.RWMutex
	dir    string
	skills map[string]SkillMeta
}

func NewLoader(dir string) *Loader {
	return &Loader{
		dir:    dir,
		skills: make(map[string]SkillMeta),
	}
}

func (l *Loader) Scan() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.skills = make(map[string]SkillMeta)

	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return nil
	}

	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".md") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(l.dir, e.Name()))
		if err != nil {
			continue
		}

		content := string(data)
		name := strings.TrimSuffix(e.Name(), ".md")
		desc := ""

		if strings.HasPrefix(content, "---") {
			parts := strings.SplitN(content[3:], "---", 2)
			if len(parts) > 0 {
				for _, line := range strings.Split(parts[0], "\n") {
					line = strings.TrimSpace(line)
					if strings.HasPrefix(line, "description:") {
						desc = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
					}
				}
			}
		}

		l.skills[name] = SkillMeta{
			Name:        name,
			Description: desc,
			Path:        filepath.Join(l.dir, e.Name()),
		}
	}

	return nil
}

func (l *Loader) List() []SkillMeta {
	l.mu.RLock()
	defer l.mu.RUnlock()

	result := make([]SkillMeta, 0, len(l.skills))
	for _, s := range l.skills {
		result = append(result, s)
	}
	return result
}

func (l *Loader) Load(name string) (string, error) {
	l.mu.RLock()
	meta, ok := l.skills[name]
	l.mu.RUnlock()

	if !ok {
		return "", os.ErrNotExist
	}

	data, err := os.ReadFile(meta.Path)
	if err != nil {
		return "", err
	}

	content := string(data)
	if strings.HasPrefix(content, "---") {
		parts := strings.SplitN(content[3:], "---", 2)
		if len(parts) == 2 {
			content = strings.TrimSpace(parts[1])
		}
	}

	return content, nil
}

func (l *Loader) Reload() error {
	return l.Scan()
}
