package types

type StreamEvent struct {
	Type string `json:"type"`
	Data any    `json:"data"`
	Step int    `json:"step"`
}

type RunOptions struct {
	MaxSteps int
}

type RunResult struct {
	Output      string
	Steps       int
	TotalTokens int
}

type SubAgentResult struct {
	Output string
	Steps  int
}

type Agent interface {
	Run(input string, opts *RunOptions) (RunResult, error)
	RunStream(input string, opts *RunOptions) (<-chan StreamEvent, error)

	AddMessage(msg Message)
	GetHistory() []Message

	SaveSession(name string) (string, error)
	LoadSession(path string, checkConsistency bool) error

	RunAsSubAgent(task string, maxSteps int) (SubAgentResult, error)
}
