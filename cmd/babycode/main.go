package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/xiaoxin/babycode/internal/agent"
	"github.com/xiaoxin/babycode/internal/config"
	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/tools"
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

	tc := memory.NewTokenCounter()
	hm := memory.NewHistoryManager(tc, cfg.Agent.ContextWindow, cfg.Memory.L1Threshold)

	ag := agent.NewSimpleAgent(llmAdapter, registry, hm, cfg.Agent, cfg.LLM)

	fmt.Println("BabyCode 已启动。输入消息，输入 /quit 退出。")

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
