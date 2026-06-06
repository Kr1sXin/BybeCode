package assembly

import (
	"fmt"

	"github.com/xiaoxin/babycode/internal/types"
)

type ToolRegistrar interface {
	Register(t types.Tool) error
}

type Builder struct {
	cfg      *types.Config
	registry ToolRegistrar
}

func NewBuilder(cfg *types.Config, registry ToolRegistrar) *Builder {
	return &Builder{cfg: cfg, registry: registry}
}

func (b *Builder) Assemble() error {
	if b.cfg.MCP.Enabled {
		for _, server := range b.cfg.MCP.Servers {
			fmt.Printf("[assembly] MCP server configured: %s (type=%s)\n", server.Name, server.Type)
		}
	}

	if b.cfg.Plugin.Enabled {
		fmt.Printf("[assembly] Plugins enabled: dir=%s\n", b.cfg.Plugin.Dir)
	}

	if b.cfg.Memory.L3Enabled {
		fmt.Printf("[assembly] TodoWrite enabled: dir=%s\n", b.cfg.Memory.TodoDir)
	}

	if b.cfg.Memory.L4Enabled {
		fmt.Printf("[assembly] DevLog enabled: dir=%s\n", b.cfg.Memory.DevLogDir)
	}

	if b.cfg.Memory.L2Enabled {
		fmt.Printf("[assembly] SessionStore enabled: dir=%s\n", b.cfg.Memory.SessionDir)
	}

	if b.cfg.Memory.L6Enabled {
		fmt.Printf("[assembly] TraceLogger enabled: dir=%s\n", b.cfg.Memory.TraceDir)
	}

	if b.cfg.Cron.Enabled {
		fmt.Printf("[assembly] Cron enabled\n")
	}

	if b.cfg.Hook.Enabled {
		fmt.Printf("[assembly] Hook system enabled: timeout=%ds\n", b.cfg.Hook.TimeoutSec)
	}

	return nil
}
