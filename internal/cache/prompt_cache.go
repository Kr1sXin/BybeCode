package cache

import (
	"crypto/sha256"
	"fmt"
	"sort"
)

type PromptCache struct {
	staticPart  string
	staticHash  string
	dynamicPart string
}

func NewPromptCache(staticPrompt string) *PromptCache {
	h := sha256.Sum256([]byte(staticPrompt))
	return &PromptCache{
		staticPart: staticPrompt,
		staticHash: fmt.Sprintf("%x", h),
	}
}

func (pc *PromptCache) SetDynamic(dynamic string) {
	pc.dynamicPart = dynamic
}

func (pc *PromptCache) Build() string {
	return pc.staticPart + "\n" + pc.dynamicPart
}

func (pc *PromptCache) StaticHash() string {
	return pc.staticHash
}

func (pc *PromptCache) IsStaticChanged(newStatic string) bool {
	h := sha256.Sum256([]byte(newStatic))
	return fmt.Sprintf("%x", h) != pc.staticHash
}

type ToolSorter struct{}

func (ts *ToolSorter) SortToolNames(names []string) []string {
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)
	return sorted
}

func ComputeSchemaHash(toolNames []string) string {
	sorted := make([]string, len(toolNames))
	copy(sorted, toolNames)
	sort.Strings(sorted)

	h := sha256.New()
	for _, name := range sorted {
		h.Write([]byte(name))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
