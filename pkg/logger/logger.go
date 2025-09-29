// Package logger provides structured logging for blockchain remittance platforms
package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

// LogLevel represents logging severity
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

// String returns string representation of log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger provides structured logging for remittance platforms
type Logger struct {
	level  LogLevel
	output *log.Logger
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Service   string                 `json:"service,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Action    string                 `json:"action,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// NewLogger creates a new structured logger
func NewLogger(level LogLevel, service string) *Logger {
	return &Logger{
		level:  level,
		output: log.New(os.Stdout, "", 0),
	}
}

// Info logs an informational message
func (l *Logger) Info(message string, data ...map[string]interface{}) {
	l.log(INFO, message, data...)
}

// Error logs an error message
func (l *Logger) Error(message string, data ...map[string]interface{}) {
	l.log(ERROR, message, data...)
}

// Warn logs a warning message
func (l *Logger) Warn(message string, data ...map[string]interface{}) {
	l.log(WARN, message, data...)
}

// Debug logs a debug message
func (l *Logger) Debug(message string, data ...map[string]interface{}) {
	l.log(DEBUG, message, data...)
}

// log performs the actual logging
func (l *Logger) log(level LogLevel, message string, data ...map[string]interface{}) {
	if level < l.level {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC(),
		Level:     level.String(),
		Message:   message,
	}

	if len(data) > 0 {
		entry.Data = data[0]
	}

	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		l.output.Printf("Failed to marshal log entry: %v", err)
		return
	}

	l.output.Println(string(jsonBytes))
}

// LogTransaction logs a generic blockchain transaction
func (l *Logger) LogTransaction(txID, status, userID string, amount float64) {
	l.Info("Transaction processed", map[string]interface{}{
		"transaction_id": txID,
		"status":        status,
		"user_id":       userID,
		"amount":        amount,
		"category":      "blockchain_transaction",
	})
}

// LogRemittance logs a cross-border remittance operation
func (l *Logger) LogRemittance(fromCountry, toCountry, corridor string, amount float64) {
	l.Info("Cross-border remittance", map[string]interface{}{
		"from_country": fromCountry,
		"to_country":   toCountry,
		"corridor":     corridor,
		"amount":       amount,
		"category":     "remittance",
	})
}
