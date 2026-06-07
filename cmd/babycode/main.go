package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/xiaoxin/babycode/internal/agent"
	"github.com/xiaoxin/babycode/internal/circuitbreaker"
	"github.com/xiaoxin/babycode/internal/command"
	"github.com/xiaoxin/babycode/internal/config"
	"github.com/xiaoxin/babycode/internal/executor"
	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/permission"
	"github.com/xiaoxin/babycode/internal/session"
	"github.com/xiaoxin/babycode/internal/tools"
	"github.com/xiaoxin/babycode/internal/trace"
)

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	llmAdapter, err := llm.NewAdapter(cfg.LLM)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化 LLM 失败: %v\n", err)
		os.Exit(1)
	}

	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取工作目录失败: %v\n", err)
		os.Exit(1)
	}

	registry := tools.NewRegistry()
	registry.Register(tools.NewFileRead(workDir, cfg.Tools.MaxResultChars))
	registry.Register(tools.NewFileWrite(workDir, cfg.Tools.BackupDir))
	registry.Register(tools.NewEdit(workDir, cfg.Tools.BackupDir))
	registry.Register(tools.NewGrep(workDir, cfg.Tools.MaxResultChars))
	registry.Register(tools.NewGlob(workDir, cfg.Tools.MaxResultChars))
	registry.Register(tools.NewBash(workDir, cfg.Tools.MaxResultChars, cfg.LLM.TimeoutSec))

	tc := memory.NewTokenCounter()
	hm := memory.NewHistoryManager(tc, cfg.Agent.ContextWindow, cfg.Memory.L1Threshold)

	breaker := circuitbreaker.NewBreaker(cfg.Tools.CircuitBreaker.MaxFailures, cfg.Tools.CircuitBreaker.ResetSec)
	exec := executor.NewExecutor(registry, breaker)

	compressor := memory.NewCompressor(3)

	checker := permission.NewChecker(
		permission.Mode(cfg.Permission.Mode),
		cfg.Permission.AlwaysAllow,
		cfg.Permission.AlwaysDeny,
	)

	tracer, _ := trace.NewLogger(cfg.Memory.TraceDir, fmt.Sprintf("session-%d", time.Now().Unix()))
	defer tracer.Close()

	var sessionStore *session.Store
	if cfg.Memory.SessionDir != "" {
		sessionStore = session.NewStore(cfg.Memory.SessionDir)
	}

	ag := agent.NewReActAgent(
		llmAdapter, registry, hm, compressor,
		breaker, exec, checker, tracer,
		sessionStore,
		cfg.Agent, cfg.LLM, cfg.Memory,
	)

	fmt.Println("BabyCode ReAct Agent 已启动。输入消息，输入 /quit 退出。")

	cmdReg := command.NewRegistry()
	cmdReg.Register(command.Command{
		Name:        "session",
		Description: "会话管理 (save <name> | list)",
		Handler: func(args []string) (string, error) {
			if len(args) == 0 {
				return "用法: /session save <name> 或 /session list", nil
			}
			switch args[0] {
			case "save":
				if len(args) < 2 {
					return "", fmt.Errorf("用法: /session save <name>")
				}
				path, err := ag.SaveSession(args[1])
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("会话已保存: %s", path), nil
			case "list":
				return "会话列表功能需要 Phase 3 支持", nil
			default:
				return "未知子命令", nil
			}
		},
	})

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "" {
			continue
		}
		if input == "/quit" || input == "/exit" {
			fmt.Println("退出。")
			break
		}

		// 优先路由 Slash Command
		isCmd, output, err := cmdReg.Execute(input)
		if isCmd {
			if err != nil {
				fmt.Fprintf(os.Stderr, "命令错误: %v\n", err)
			} else {
				fmt.Println(output)
			}
			continue
		}

		result, err := ag.Run(input, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			continue
		}
		fmt.Println(result.Output)
	}
}
