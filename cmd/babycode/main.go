package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/xiaoxin/babycode/internal/agent"
	"github.com/xiaoxin/babycode/internal/circuitbreaker"
	"github.com/xiaoxin/babycode/internal/config"
	"github.com/xiaoxin/babycode/internal/executor"
	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/permission"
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

	ag := agent.NewReActAgent(
		llmAdapter, registry, hm, compressor,
		breaker, exec, checker, tracer,
		cfg.Agent, cfg.LLM, cfg.Memory,
	)

	fmt.Println("BabyCode ReAct Agent 已启动。输入消息，输入 /quit 退出。")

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

		result, err := ag.Run(input, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			continue
		}
		fmt.Println(result.Output)
	}
}
