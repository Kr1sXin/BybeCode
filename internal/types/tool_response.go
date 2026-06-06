package types

import "time"

type ToolStatus string

const (
	ToolSuccess ToolStatus = "SUCCESS"
	ToolPartial ToolStatus = "PARTIAL"
	ToolError   ToolStatus = "ERROR"
)

type ErrorCode string

const (
	ErrInvalidParam     ErrorCode = "INVALID_PARAM"
	ErrFileNotFound     ErrorCode = "FILE_NOT_FOUND"
	ErrPermissionDenied ErrorCode = "PERMISSION_DENIED"
	ErrConflict         ErrorCode = "CONFLICT"
	ErrCircuitOpen      ErrorCode = "CIRCUIT_OPEN"
	ErrRateLimited      ErrorCode = "RATE_LIMITED"
	ErrTimeout          ErrorCode = "TIMEOUT"
	ErrNetworkError     ErrorCode = "NETWORK_ERROR"
	ErrAuthError        ErrorCode = "AUTH_ERROR"
	ErrContentTooLarge  ErrorCode = "CONTENT_TOO_LARGE"
	ErrShellInjection   ErrorCode = "SHELL_INJECTION_DETECTED"
	ErrUnsupportedOp    ErrorCode = "UNSUPPORTED_OPERATION"
	ErrFileIsDirectory  ErrorCode = "FILE_IS_DIRECTORY"
	ErrNotAFile         ErrorCode = "NOT_A_FILE"
	ErrUnknown          ErrorCode = "UNKNOWN"
)

type ErrorInfo struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Detail  string    `json:"detail,omitempty"`
}

type ToolStats struct {
	DurationMs int64 `json:"duration_ms"`
	TokensUsed int   `json:"tokens_used"`
}

type ToolContext struct {
	ToolName  string    `json:"tool_name"`
	Timestamp time.Time `json:"timestamp"`
}

type ToolResponse struct {
	Status    ToolStatus   `json:"status"`
	Text      string       `json:"text"`
	Data      any          `json:"data,omitempty"`
	ErrorInfo *ErrorInfo   `json:"error_info,omitempty"`
	Stats     *ToolStats   `json:"stats,omitempty"`
	Context   *ToolContext `json:"context,omitempty"`
}

func NewSuccessResponse(text string, data any) ToolResponse {
	return ToolResponse{
		Status: ToolSuccess,
		Text:   text,
		Data:   data,
		Context: &ToolContext{Timestamp: time.Now()},
	}
}

func NewErrorResponse(code ErrorCode, message, detail string) ToolResponse {
	return ToolResponse{
		Status: ToolError,
		Text:   message,
		ErrorInfo: &ErrorInfo{
			Code:    code,
			Message: message,
			Detail:  detail,
		},
		Context: &ToolContext{Timestamp: time.Now()},
	}
}
