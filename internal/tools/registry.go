package tools

import (
	"fmt"
	"sort"
	"time"

	"github.com/cloudwego/eino/schema"

	"github.com/xiaoxin/babycode/internal/types"
)

type ToolRegistry struct {
	tools map[string]types.Tool
}

func NewRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]types.Tool),
	}
}

func (r *ToolRegistry) Register(t types.Tool) error {
	name := t.Name()
	if _, ok := r.tools[name]; ok {
		return fmt.Errorf("tool %q already registered", name)
	}
	r.tools[name] = t
	return nil
}

func (r *ToolRegistry) Get(name string) (types.Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *ToolRegistry) List() []types.Tool {
	list := make([]types.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name() < list[j].Name()
	})
	return list
}

func (r *ToolRegistry) Execute(name string, params map[string]any) types.ToolResponse {
	t, ok := r.tools[name]
	if !ok {
		return types.NewErrorResponse(
			types.ErrUnknown,
			fmt.Sprintf("unknown tool: %s", name),
			"",
		)
	}

	if errInfo := t.Validate(params); errInfo != nil {
		return types.ToolResponse{
			Status:    types.ToolError,
			Text:      errInfo.Message,
			ErrorInfo: errInfo,
			Context:   &types.ToolContext{Timestamp: time.Now()},
		}
	}

	resp := t.Run(params)
	if resp.Context == nil {
		resp.Context = &types.ToolContext{Timestamp: time.Now()}
	}
	resp.Context.ToolName = name
	return resp
}

func paramTypeToEino(pt types.ParameterType) schema.DataType {
	switch pt {
	case types.ParamString:
		return schema.String
	case types.ParamInt:
		return schema.Integer
	case types.ParamFloat:
		return schema.Number
	case types.ParamBool:
		return schema.Boolean
	case types.ParamArray:
		return schema.Array
	case types.ParamObject:
		return schema.Object
	default:
		return schema.String
	}
}

func (r *ToolRegistry) ToEinoSchema() []*schema.ToolInfo {
	tools := r.List()
	infos := make([]*schema.ToolInfo, 0, len(tools))

	for _, t := range tools {
		params := t.Parameters()
		if len(params) == 0 {
			infos = append(infos, &schema.ToolInfo{
				Name: t.Name(),
				Desc: t.Description(),
			})
			continue
		}

		props := make(map[string]*schema.ParameterInfo, len(params))
		for _, p := range params {
			props[p.Name] = &schema.ParameterInfo{
				Type:     paramTypeToEino(p.Type),
				Desc:     p.Description,
				Enum:     p.Enum,
				Required: p.Required,
			}
		}

		infos = append(infos, &schema.ToolInfo{
			Name:        t.Name(),
			Desc:        t.Description(),
			ParamsOneOf: schema.NewParamsOneOfByParams(props),
		})
	}

	return infos
}
