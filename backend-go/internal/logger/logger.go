package logger

import (
	"encoding/json"
	"fmt"
	"time"
)

type LogEntry struct {
	Time    string                 `json:"time"`
	Level   string                 `json:"level"`
	Message string                 `json:"message"`
	Fields  map[string]interface{} `json:"fields,omitempty"`
}

func logMessage(level, message string, fields map[string]interface{}) {
	entry := LogEntry{
		Time:    time.Now().Format(time.RFC3339),
		Level:   level,
		Message: message,
		Fields:  fields,
	}
	data, err := json.Marshal(entry)
	if err == nil {
		fmt.Println(string(data))
	} else {
		// Fallback JSON in case marshalling fails
		fmt.Printf(`{"time":"%s","level":"error","message":"failed to marshal log"}`+"\n", time.Now().Format(time.RFC3339))
	}
}

// Info logs a message with level INFO
func Info(message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	logMessage("info", message, f)
}

// Warn logs a message with level WARN
func Warn(message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	logMessage("warn", message, f)
}

// Error logs a message with level ERROR
func Error(message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	logMessage("error", message, f)
}
