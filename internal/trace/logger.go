package trace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type EventType string

const (
	EventAgentStart  EventType = "agent.start"
	EventAgentFinish EventType = "agent.finish"
	EventAgentError  EventType = "agent.error"
	EventStepStart   EventType = "step.start"
	EventStepFinish  EventType = "step.finish"
	EventLLMStart    EventType = "llm.start"
	EventLLMFinish   EventType = "llm.finish"
	EventToolPreUse  EventType = "tool.pre_use"
	EventToolPostUse EventType = "tool.post_use"
	EventError       EventType = "error"
)

type Event struct {
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Step      int                    `json:"step,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

type Logger struct {
	mu        sync.Mutex
	jsonlFile *os.File
	htmlFile  *os.File
	dir       string
	sessionID string
	events    []Event
}

func NewLogger(dir string, sessionID string) (*Logger, error) {
	os.MkdirAll(dir, 0755)

	jsonlPath := filepath.Join(dir, sessionID+".jsonl")
	jsonlFile, err := os.OpenFile(jsonlPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open jsonl: %w", err)
	}

	htmlPath := filepath.Join(dir, sessionID+".html")
	htmlFile, err := os.OpenFile(htmlPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		jsonlFile.Close()
		return nil, fmt.Errorf("open html: %w", err)
	}

	htmlFile.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>Trace</title>
<style>body{font-family:monospace;background:#1e1e1e;color:#d4d4d4;padding:20px}
.event{margin:4px 0;padding:8px;border-left:3px solid #555}
.agent\.start,.agent\.finish{border-color:#4ec9b0}.error{border-color:#f44747}
.tool\.pre_use,.tool\.post_use{border-color:#569cd6}.llm\.start,.llm\.finish{border-color:#dcdcaa}
.step\.start,.step\.finish{border-color:#ce9178}
.time{color:#888;font-size:0.85em}.detail{display:none;margin-top:4px;white-space:pre-wrap}
.event:hover .detail{display:block}</style></head><body><h1>Trace</h1>`)

	return &Logger{
		jsonlFile: jsonlFile,
		htmlFile:  htmlFile,
		dir:       dir,
		sessionID: sessionID,
	}, nil
}

func (l *Logger) Log(event Event) {
	l.mu.Lock()
	defer l.mu.Unlock()

	event.Timestamp = time.Now()
	sanitize(&event)

	jsonData, _ := json.Marshal(event)
	l.jsonlFile.Write(jsonData)
	l.jsonlFile.Write([]byte("\n"))

	typeClass := strings.ReplaceAll(string(event.Type), ".", "\\.")
	l.htmlFile.WriteString(fmt.Sprintf(
		`<div class="event %s"><span class="time">%s</span> <strong>%s</strong> step=%d%s</div>`+"\n",
		typeClass,
		event.Timestamp.Format("15:04:05.000"),
		event.Type,
		event.Step,
		buildHTMLDetail(event.Data),
	))

	l.events = append(l.events, event)
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.htmlFile.WriteString("</body></html>")
	l.jsonlFile.Close()
	l.htmlFile.Close()
}

func sanitize(event *Event) {
	if event.Data != nil {
		for k, v := range event.Data {
			if s, ok := v.(string); ok {
				if strings.Contains(strings.ToLower(k), "key") || strings.Contains(strings.ToLower(k), "token") {
					if len(s) > 8 {
						event.Data[k] = s[:4] + "***"
					}
				}
			}
		}
	}
}

func buildHTMLDetail(data map[string]interface{}) string {
	if data == nil {
		return ""
	}
	jsonData, _ := json.MarshalIndent(data, "", "  ")
	return fmt.Sprintf("<div class=\"detail\">%s</div>", string(jsonData))
}
