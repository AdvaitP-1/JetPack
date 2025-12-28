// Package logging provides structured logging for Jetpack.
package logging

import (
	"io"
	"log"
	"os"
)

// Level represents a log level.
type Level int

const (
	// LevelDebug is the debug level.
	LevelDebug Level = iota
	// LevelInfo is the info level.
	LevelInfo
	// LevelWarn is the warn level.
	LevelWarn
	// LevelError is the error level.
	LevelError
)

// Logger is a structured logger.
type Logger struct {
	level  Level
	stdout *log.Logger
	stderr *log.Logger
}

// NewLogger creates a new logger.
func NewLogger(level Level, stdout, stderr io.Writer) *Logger {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}

	return &Logger{
		level:  level,
		stdout: log.New(stdout, "", log.LstdFlags),
		stderr: log.New(stderr, "", log.LstdFlags),
	}
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, fields ...interface{}) {
	if l.level <= LevelDebug {
		l.stdout.Printf("[DEBUG] %s %v", msg, fields)
	}
}

// Info logs an info message.
func (l *Logger) Info(msg string, fields ...interface{}) {
	if l.level <= LevelInfo {
		l.stdout.Printf("[INFO] %s %v", msg, fields)
	}
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, fields ...interface{}) {
	if l.level <= LevelWarn {
		l.stderr.Printf("[WARN] %s %v", msg, fields)
	}
}

// Error logs an error message.
func (l *Logger) Error(msg string, fields ...interface{}) {
	if l.level <= LevelError {
		l.stderr.Printf("[ERROR] %s %v", msg, fields)
	}
}

// Global logger instance
var global = NewLogger(LevelInfo, os.Stdout, os.Stderr)

// SetLevel sets the global log level.
func SetLevel(level Level) {
	global.level = level
}

// Debug logs a debug message using the global logger.
func Debug(msg string, fields ...interface{}) {
	global.Debug(msg, fields...)
}

// Info logs an info message using the global logger.
func Info(msg string, fields ...interface{}) {
	global.Info(msg, fields...)
}

// Warn logs a warning message using the global logger.
func Warn(msg string, fields ...interface{}) {
	global.Warn(msg, fields...)
}

// Error logs an error message using the global logger.
func Error(msg string, fields ...interface{}) {
	global.Error(msg, fields...)
}


