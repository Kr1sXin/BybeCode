package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cloudwego/eino/schema"

	openai "github.com/cloudwego/eino-ext/components/model/openai"

	"github.com/xiaoxin/babycode/internal/types"
)

// Adapter wraps the Eino openai ChatModel for LLM invocations.
type Adapter struct {
	model *openai.ChatModel
	cfg   types.LLMConfig
}

// NewAdapter creates a new Adapter from LLMConfig.
func NewAdapter(cfg types.LLMConfig) (*Adapter, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api_key is empty: set in config.yaml or BABYCODE_API_KEY env")
	}

	maxTokens := cfg.MaxTokens
	temperature := float32(cfg.Temperature)
	topP := float32(cfg.TopP)

	ctx := context.Background()
	m, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL:     cfg.BaseURL,
		APIKey:      cfg.APIKey,
		Model:       cfg.Model,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		TopP:        &topP,
		Timeout:     time.Duration(cfg.TimeoutSec) * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("create chat model: %w", err)
	}

	return &Adapter{model: m, cfg: cfg}, nil
}

// toEinoMessages converts internal Message slice to Eino schema.Message slice.
func toEinoMessages(messages []types.Message) []*schema.Message {
	result := make([]*schema.Message, 0, len(messages))
	for _, m := range messages {
		einoMsg := &schema.Message{
			Role:       schema.RoleType(m.Role),
			Content:    m.Content,
			Name:       m.Name,
			ToolCallID: m.ToolCallID,
		}

		if len(m.ToolCalls) > 0 {
			einoMsg.ToolCalls = make([]schema.ToolCall, len(m.ToolCalls))
			for i, tc := range m.ToolCalls {
				argsJSON, _ := json.Marshal(tc.Arguments)
				einoMsg.ToolCalls[i] = schema.ToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: schema.FunctionCall{
						Name:      tc.Name,
						Arguments: string(argsJSON),
					},
				}
			}
		}

		result = append(result, einoMsg)
	}
	return result
}

// fromEinoMessage converts an Eino schema.Message back to internal types.Message.
func fromEinoMessage(msg *schema.Message) types.Message {
	m := types.Message{
		Role:       types.Role(msg.Role),
		Content:    msg.Content,
		ToolCallID: msg.ToolCallID,
		Name:       msg.Name,
		Timestamp:  time.Now(),
	}

	if len(msg.ToolCalls) > 0 {
		m.ToolCalls = make([]types.ToolCall, 0, len(msg.ToolCalls))
		for _, tc := range msg.ToolCalls {
			var args map[string]any
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
				args = make(map[string]any)
			}
			m.ToolCalls = append(m.ToolCalls, types.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: args,
			})
		}
	}

	return m
}

// Invoke sends messages to the LLM and returns the response message.
func (a *Adapter) Invoke(ctx context.Context, messages []types.Message) (types.Message, error) {
	einoMsgs := toEinoMessages(messages)
	resp, err := a.model.Generate(ctx, einoMsgs)
	if err != nil {
		return types.Message{}, fmt.Errorf("llm invoke: %w", err)
	}
	return fromEinoMessage(resp), nil
}

// InvokeWithTools sends messages with available tool schemas and returns the response.
func (a *Adapter) InvokeWithTools(ctx context.Context, messages []types.Message, tools []*schema.ToolInfo) (types.Message, error) {
	einoMsgs := toEinoMessages(messages)
	toolModel, err := a.model.WithTools(tools)
	if err != nil {
		return types.Message{}, fmt.Errorf("bind tools: %w", err)
	}
	resp, err := toolModel.Generate(ctx, einoMsgs)
	if err != nil {
		return types.Message{}, fmt.Errorf("llm invoke with tools: %w", err)
	}
	return fromEinoMessage(resp), nil
}

// EstimateTokens estimates the number of tokens in the given text.
func (a *Adapter) EstimateTokens(text string) int {
	runes := []rune(text)
	if len(runes) == 0 {
		return 0
	}
	return len(runes) / 4
}
