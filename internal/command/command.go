package command

import (
	"fmt"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type Command struct {
	Name        string
	Description string
	Args        []types.Parameter
	Handler     func(args []string) (string, error)
}

type Registry struct {
	commands map[string]Command
}

func NewRegistry() *Registry {
	r := &Registry{commands: make(map[string]Command)}
	r.registerBuiltins()
	return r
}

func (r *Registry) registerBuiltins() {
	r.Register(Command{
		Name:        "help",
		Description: "显示所有可用命令",
		Handler: func(args []string) (string, error) {
			var list []string
			for _, cmd := range r.commands {
				list = append(list, fmt.Sprintf("/%-15s %s", cmd.Name, cmd.Description))
			}
			return strings.Join(list, "\n"), nil
		},
	})

	r.Register(Command{
		Name:        "clear",
		Description: "清空当前会话历史",
		Handler:     func(args []string) (string, error) { return "会话已清空", nil },
	})

	r.Register(Command{
		Name:        "cost",
		Description: "查看当前会话 Token 和成本统计",
		Handler:     func(args []string) (string, error) { return "Token 统计: (需要 agent 注入)", nil },
	})
}

func (r *Registry) Register(cmd Command) {
	r.commands[cmd.Name] = cmd
}

func (r *Registry) Execute(input string) (bool, string, error) {
	if !strings.HasPrefix(input, "/") {
		return false, "", nil
	}

	parts := strings.Fields(input)
	if len(parts) == 0 {
		return false, "", nil
	}

	cmdName := strings.TrimPrefix(parts[0], "/")
	cmd, ok := r.commands[cmdName]
	if !ok {
		return true, "", fmt.Errorf("未知命令: /%s，输入 /help 查看可用命令", cmdName)
	}

	output, err := cmd.Handler(parts[1:])
	return true, output, err
}

func (r *Registry) List() []Command {
	result := make([]Command, 0, len(r.commands))
	for _, cmd := range r.commands {
		result = append(result, cmd)
	}
	return result
}
