package logger

import (
	"encoding/json"

	"github.com/logdyhq/logdy-core/logdy"
)

// LogdyWriter is an io.Writer that forwards logs to Logdy
type LogdyWriter struct {
	logdyLogger logdy.Logdy
}

// NewLogdyWriter creates a new LogdyWriter
func NewLogdyWriter(logdyLogger logdy.Logdy) *LogdyWriter {
	return &LogdyWriter{
		logdyLogger: logdyLogger,
	}
}

// Write implements io.Writer interface
func (w *LogdyWriter) Write(p []byte) (n int, err error) {
	if w.logdyLogger == nil {
		return len(p), nil
	}

	// Parse the JSON log from zerolog
	var logData map[string]interface{}
	if err := json.Unmarshal(p, &logData); err != nil {
		// If not valid JSON, just send as string
		w.logdyLogger.LogString(string(p))
		return len(p), nil
	}

	// Convert to Logdy fields
	fields := logdy.Fields(logData)

	// Send to Logdy
	w.logdyLogger.Log(fields)

	return len(p), nil
}
