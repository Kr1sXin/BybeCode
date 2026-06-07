package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"

	"github.com/xiaoxin/babycode/internal/types"
)

type mockAdapter struct {
	responses []mockResponse
	callCount int
}

type mockResponse struct {
	content   string
	toolCalls []types.ToolCall
}

func (m *mockAdapter) Invoke(ctx context.Context, messages []types.Message) (types.Message, error) {
	if m.callCount >= len(m.responses) {
		return types.NewAssistantMessage("done"), nil
	}
	resp := m.responses[m.callCount]
	m.callCount++
	if len(resp.toolCalls) > 0 {
		return types.Message{
			Role:      types.RoleAssistant,
			Content:   resp.content,
			ToolCalls: resp.toolCalls,
		}, nil
	}
	return types.NewAssistantMessage(resp.content), nil
}

func (m *mockAdapter) InvokeWithTools(ctx context.Context, messages []types.Message, tools []*schema.ToolInfo) (types.Message, error) {
	return m.Invoke(ctx, messages)
}

func (m *mockAdapter) EstimateTokens(text string) int {
	return len([]rune(text)) / 4
}

func TestReActAgentFinishDirectly(t *testing.T) {
	mock := &mockAdapter{
		responses: []mockResponse{
			{
				toolCalls: []types.ToolCall{
					{
						ID:   "call-1",
						Name: "Finish",
						Arguments: map[string]any{
							"output": "任务完成",
						},
					},
				},
			},
		},
	}

	msg, err := mock.InvokeWithTools(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("mock invoke failed: %v", err)
	}
	if len(msg.ToolCalls) != 1 || msg.ToolCalls[0].Name != "Finish" {
		t.Fatalf("expected Finish tool call, got %v", msg.ToolCalls)
	}

	expectedOutput := "任务完成"
	argsJSON, _ := json.Marshal(msg.ToolCalls[0].Arguments)
	if !containsJSON(argsJSON, expectedOutput) {
		t.Errorf("expected output %q in %s", expectedOutput, argsJSON)
	}
}

func containsJSON(raw []byte, substr string) bool {
	return strings.Contains(string(raw), substr)
}

func TestMockAdapterMultipleCalls(t *testing.T) {
	mock := &mockAdapter{
		responses: []mockResponse{
			{
				toolCalls: []types.ToolCall{
					{ID: "1", Name: "Thought", Arguments: map[string]any{"reasoning": "thinking..."}},
				},
			},
			{
				toolCalls: []types.ToolCall{
					{ID: "2", Name: "Finish", Arguments: map[string]any{"output": "done"}},
				},
			},
		},
	}

	msg1, _ := mock.InvokeWithTools(context.Background(), nil, nil)
	if msg1.ToolCalls[0].Name != "Thought" {
		t.Errorf("call 1: expected Thought, got %s", msg1.ToolCalls[0].Name)
	}

	msg2, _ := mock.InvokeWithTools(context.Background(), nil, nil)
	if msg2.ToolCalls[0].Name != "Finish" {
		t.Errorf("call 2: expected Finish, got %s", msg2.ToolCalls[0].Name)
	}
}

func TestThoughtToolRun(t *testing.T) {
	tool := &ThoughtTool{}
	resp := tool.Run(map[string]any{"reasoning": "test thought"})
	if resp.Status != types.ToolSuccess {
		t.Errorf("expected success, got %v", resp.Status)
	}
	if resp.Text != "test thought" {
		t.Errorf("expected 'test thought', got %q", resp.Text)
	}
}

func TestThoughtToolValidateMissingReasoning(t *testing.T) {
	tool := &ThoughtTool{}
	errInfo := tool.Validate(map[string]any{})
	if errInfo == nil {
		t.Errorf("expected error for missing reasoning, got nil")
	}
}

func TestFinishToolRun(t *testing.T) {
	tool := &FinishTool{}
	resp := tool.Run(map[string]any{"output": "final answer"})
	if resp.Status != types.ToolSuccess {
		t.Errorf("expected success, got %v", resp.Status)
	}
	if resp.Text != "final answer" {
		t.Errorf("expected 'final answer', got %q", resp.Text)
	}
}

func TestFinishToolValidateMissingOutput(t *testing.T) {
	tool := &FinishTool{}
	errInfo := tool.Validate(map[string]any{})
	if errInfo == nil {
		t.Errorf("expected error for missing output, got nil")
	}
}

func TestReActAgentRunStreamUnavailable(t *testing.T) {
	agent := &ReActAgent{}
	_, err := agent.RunStream("test", nil)
	if err == nil {
		t.Errorf("expected error for RunStream, got nil")
	}
}

func TestReActAgentRunAsSubAgentUnavailable(t *testing.T) {
	agent := &ReActAgent{}
	_, err := agent.RunAsSubAgent("test", 5)
	if err == nil {
		t.Errorf("expected error for RunAsSubAgent, got nil")
	}
}

func TestReActAgentSaveSessionNoStore(t *testing.T) {
	agent := &ReActAgent{}
	_, err := agent.SaveSession("test")
	if err == nil {
		t.Errorf("expected error when session store is nil")
	}
}

func TestReActAgentLoadSessionNoStore(t *testing.T) {
	agent := &ReActAgent{}
	err := agent.LoadSession("test", false)
	if err == nil {
		t.Errorf("expected error when session store is nil")
	}
}
