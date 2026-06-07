package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"

	"github.com/xiaoxin/babycode/internal/types"
)

type TransportType string

const (
	TransportStdio TransportType = "stdio"
	TransportSSE   TransportType = "sse"
)

type MCPServerConfig struct {
	Name    string
	Command string
	Args    []string
	URL     string
	Type    TransportType
}

type MCPToolInfo struct {
	ServerName  string
	Name        string
	Description string
	Parameters  []types.Parameter
}

type MCPAdapter struct {
	configs []MCPServerConfig
	mu      sync.RWMutex
	tools   map[string]MCPToolInfo
	servers map[string]*exec.Cmd
	stdins  map[string]io.WriteCloser
	stdouts map[string]*bufio.Scanner
}

func NewMCPAdapter(configs []MCPServerConfig) *MCPAdapter {
	return &MCPAdapter{
		configs: configs,
		tools:   make(map[string]MCPToolInfo),
		servers: make(map[string]*exec.Cmd),
		stdins:  make(map[string]io.WriteCloser),
		stdouts: make(map[string]*bufio.Scanner),
	}
}

func (m *MCPAdapter) Connect(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, cfg := range m.configs {
		if cfg.Name != name {
			continue
		}

		switch cfg.Type {
		case TransportStdio:
			return m.connectStdio(cfg)
		case TransportSSE:
			return m.connectSSE(cfg)
		}
	}
	return fmt.Errorf("server %s not found in config", name)
}

func (m *MCPAdapter) connectStdio(cfg MCPServerConfig) error {
	cmd := exec.Command(cfg.Command, cfg.Args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start mcp server: %w", err)
	}

	m.servers[cfg.Name] = cmd
	m.stdins[cfg.Name] = stdin
	m.stdouts[cfg.Name] = bufio.NewScanner(stdout)

	initReq := map[string]any{
		"jsonrpc": "2.0",
		"method":  "initialize",
		"id":      1,
		"params": map[string]any{
			"protocolVersion": "0.1.0",
		},
	}
	reqData, _ := json.Marshal(initReq)
	stdin.Write(reqData)
	stdin.Write([]byte("\n"))

	scanner := bufio.NewScanner(stdout)
	if scanner.Scan() {
		var resp map[string]any
		if json.Unmarshal(scanner.Bytes(), &resp) == nil {
			listReq := map[string]any{
				"jsonrpc": "2.0",
				"method":  "tools/list",
				"id":      2,
			}
			listData, _ := json.Marshal(listReq)
			stdin.Write(listData)
			stdin.Write([]byte("\n"))

			if scanner.Scan() {
				var listResp map[string]any
				if json.Unmarshal(scanner.Bytes(), &listResp) == nil {
					if result, ok := listResp["result"].(map[string]any); ok {
						if tools, ok := result["tools"].([]any); ok {
							for _, t := range tools {
								toolMap, ok := t.(map[string]any)
								if !ok {
									continue
								}
								name, _ := toolMap["name"].(string)
								desc, _ := toolMap["description"].(string)

								fullName := "mcp__" + cfg.Name + "__" + name
								m.tools[fullName] = MCPToolInfo{
									ServerName:  cfg.Name,
									Name:        fullName,
									Description: fmt.Sprintf("[MCP:%s] %s", cfg.Name, desc),
								}
							}
						}
					}
				}
			}
		}
	}

	return nil
}

func (m *MCPAdapter) connectSSE(cfg MCPServerConfig) error {
	return fmt.Errorf("sse transport not yet implemented: server=%s url=%s", cfg.Name, cfg.URL)
}

func (m *MCPAdapter) ListTools() []MCPToolInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]MCPToolInfo, 0, len(m.tools))
	for _, t := range m.tools {
		result = append(result, t)
	}
	return result
}

func (m *MCPAdapter) Execute(serverName, toolName string, params map[string]any) types.ToolResponse {
	m.mu.RLock()
	stdin, ok := m.stdins[serverName]
	scanner, scannerOk := m.stdouts[serverName]
	m.mu.RUnlock()

	if !ok || !scannerOk {
		return types.NewErrorResponse(types.ErrUnknown, fmt.Sprintf("mcp server %s not connected", serverName), "")
	}

	req := map[string]any{
		"jsonrpc": "2.0",
		"method":  "tools/call",
		"id":      3,
		"params": map[string]any{
			"name":      toolName,
			"arguments": params,
		},
	}
	reqData, _ := json.Marshal(req)
	_, err := stdin.Write(append(reqData, '\n'))
	if err != nil {
		return types.NewErrorResponse(types.ErrNetworkError, fmt.Sprintf("mcp write failed: %v", err), "")
	}

	if !scanner.Scan() {
		return types.NewErrorResponse(types.ErrNetworkError, "mcp server returned no response", "")
	}

	var resp map[string]any
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return types.NewErrorResponse(types.ErrUnknown, fmt.Sprintf("mcp parse error: %v", err), string(scanner.Bytes()))
	}

	if errObj, ok := resp["error"]; ok {
		return types.NewErrorResponse(types.ErrUnknown, fmt.Sprintf("mcp error: %v", errObj), "")
	}

	result, _ := json.Marshal(resp["result"])
	return types.ToolResponse{
		Status: types.ToolSuccess,
		Text:   string(result),
		Data:   resp["result"],
	}
}

func (m *MCPAdapter) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, cmd := range m.servers {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		delete(m.servers, name)
	}

	for name, w := range m.stdins {
		w.Close()
		delete(m.stdins, name)
	}

	for name := range m.stdouts {
		delete(m.stdouts, name)
	}
}
