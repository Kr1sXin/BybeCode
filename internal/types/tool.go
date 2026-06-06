package types

type ParameterType string

const (
	ParamString ParameterType = "string"
	ParamInt    ParameterType = "integer"
	ParamFloat  ParameterType = "number"
	ParamBool   ParameterType = "boolean"
	ParamArray  ParameterType = "array"
	ParamObject ParameterType = "object"
)

type Parameter struct {
	Name        string        `json:"name"`
	Type        ParameterType `json:"type"`
	Description string        `json:"description"`
	Required    bool          `json:"required"`
	Default     any           `json:"default,omitempty"`
	Enum        []string      `json:"enum,omitempty"`
}

type Tool interface {
	Name() string
	Description() string
	Parameters() []Parameter

	IsReadOnly() bool
	IsDestructive() bool
	IsConcurrencySafe() bool

	AlwaysLoad() bool
	SearchHint() string
	MaxResultChars() int

	Run(params map[string]any) ToolResponse
	Validate(params map[string]any) *ErrorInfo
}
