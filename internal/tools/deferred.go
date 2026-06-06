package tools

import (
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type DeferredLoader struct {
	threshold int
}

func NewDeferredLoader(threshold int) *DeferredLoader {
	return &DeferredLoader{threshold: threshold}
}

func (dl *DeferredLoader) ShouldDefer(tools []types.Tool) bool {
	return len(tools) > dl.threshold
}

func (dl *DeferredLoader) Partition(tools []types.Tool) (alwaysLoad []types.Tool, deferred []types.Tool) {
	for _, t := range tools {
		if t.AlwaysLoad() {
			alwaysLoad = append(alwaysLoad, t)
		} else {
			deferred = append(deferred, t)
		}
	}
	return
}

type ToolSearch struct {
	registry *ToolRegistry
}

func NewToolSearch(registry *ToolRegistry) *ToolSearch {
	return &ToolSearch{registry: registry}
}

func (ts *ToolSearch) Search(keyword string) []types.Tool {
	all := ts.registry.List()
	var matches []types.Tool
	kw := strings.ToLower(keyword)

	for _, t := range all {
		hint := strings.ToLower(t.SearchHint())
		name := strings.ToLower(t.Name())
		desc := strings.ToLower(t.Description())

		if strings.Contains(name, kw) || strings.Contains(desc, kw) || strings.Contains(hint, kw) {
			matches = append(matches, t)
		}
	}

	if len(matches) > 5 {
		matches = matches[:5]
	}

	return matches
}
