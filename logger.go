package logger

import (
	"fmt"
	"os"
	"time"
)

// ANSI color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorGray   = "\033[90m"
)

// LogLevel represents the different logging levels
type LogLevel int

const (
	VERBOSE LogLevel = iota
	DEBUG
	INFO
	SUCCESS
	WARNING
	ERROR
)

// Logger represents the main logger structure
type Logger struct {
	level     LogLevel
	showTime  bool
	colorized bool
	prefix    string
}

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	return &Logger{
		level:     INFO,
		showTime:  true,
		colorized: true,
		prefix:    "",
	}
}

// SetLevel sets the minimum logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// SetShowTime enables or disables timestamp in logs
func (l *Logger) SetShowTime(show bool) {
	l.showTime = show
}

// SetColorized enables or disables colored output
func (l *Logger) SetColorized(colorized bool) {
	l.colorized = colorized
}

// SetPrefix sets a prefix for all log messages
func (l *Logger) SetPrefix(prefix string) {
	l.prefix = prefix
}

// formatMessage formats the log message with timestamp, level, and color
func (l *Logger) formatMessage(level LogLevel, color, levelText, message string) string {
	var result string

	// Add timestamp if enabled
	if l.showTime {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		result += fmt.Sprintf("[%s] ", timestamp)
	}

	// Add prefix if set
	if l.prefix != "" {
		result += fmt.Sprintf("[%s] ", l.prefix)
	}

	// Add level with color
	if l.colorized {
		result += fmt.Sprintf("%s[%s]%s ", color, levelText, ColorReset)
	} else {
		result += fmt.Sprintf("[%s] ", levelText)
	}

	// Add message with color if enabled
	if l.colorized {
		result += fmt.Sprintf("%s%s%s", color, message, ColorReset)
	} else {
		result += message
	}

	return result
}

// shouldLog checks if the message should be logged based on current level
func (l *Logger) shouldLog(level LogLevel) bool {
	return level >= l.level
}

// Verbose logs a verbose message (lowest priority)
func (l *Logger) Verbose(message string, args ...interface{}) {
	if !l.shouldLog(VERBOSE) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(VERBOSE, ColorGray, "VERBOSE", msg)
	fmt.Println(formatted)
}

// Debug logs a debug message
func (l *Logger) Debug(message string, args ...interface{}) {
	if !l.shouldLog(DEBUG) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(DEBUG, ColorCyan, "DEBUG", msg)
	fmt.Println(formatted)
}

// Info logs an informational message
func (l *Logger) Info(message string, args ...interface{}) {
	if !l.shouldLog(INFO) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(INFO, ColorBlue, "INFO", msg)
	fmt.Println(formatted)
}

// Success logs a success message
func (l *Logger) Success(message string, args ...interface{}) {
	if !l.shouldLog(SUCCESS) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(SUCCESS, ColorGreen, "SUCCESS", msg)
	fmt.Println(formatted)
}

// Warning logs a warning message
func (l *Logger) Warning(message string, args ...interface{}) {
	if !l.shouldLog(WARNING) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(WARNING, ColorYellow, "WARNING", msg)
	fmt.Println(formatted)
}

// Error logs an error message
func (l *Logger) Error(message string, args ...interface{}) {
	if !l.shouldLog(ERROR) {
		return
	}
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(ERROR, ColorRed, "ERROR", msg)
	fmt.Fprintln(os.Stderr, formatted)
}

// Fatal logs an error message and exits the program
func (l *Logger) Fatal(message string, args ...interface{}) {
	msg := fmt.Sprintf(message, args...)
	formatted := l.formatMessage(ERROR, ColorRed, "FATAL", msg)
	fmt.Fprintln(os.Stderr, formatted)
	os.Exit(1)
}

// Global logger instance for package-level functions
var defaultLogger = NewLogger()

// Package-level convenience functions using the default logger

// SetLevel sets the logging level for the default logger
func SetLevel(level LogLevel) {
	defaultLogger.SetLevel(level)
}

// SetShowTime enables or disables timestamp for the default logger
func SetShowTime(show bool) {
	defaultLogger.SetShowTime(show)
}

// SetColorized enables or disables colored output for the default logger
func SetColorized(colorized bool) {
	defaultLogger.SetColorized(colorized)
}

// SetPrefix sets a prefix for the default logger
func SetPrefix(prefix string) {
	defaultLogger.SetPrefix(prefix)
}

// Verbose logs a verbose message using the default logger
func Verbose(message string, args ...interface{}) {
	defaultLogger.Verbose(message, args...)
}

// Debug logs a debug message using the default logger
func Debug(message string, args ...interface{}) {
	defaultLogger.Debug(message, args...)
}

// Info logs an informational message using the default logger
func Info(message string, args ...interface{}) {
	defaultLogger.Info(message, args...)
}

// Success logs a success message using the default logger
func Success(message string, args ...interface{}) {
	defaultLogger.Success(message, args...)
}

// Warning logs a warning message using the default logger
func Warning(message string, args ...interface{}) {
	defaultLogger.Warning(message, args...)
}

// Error logs an error message using the default logger
func Error(message string, args ...interface{}) {
	defaultLogger.Error(message, args...)
}

// Fatal logs an error message and exits using the default logger
func Fatal(message string, args ...interface{}) {
	defaultLogger.Fatal(message, args...)
}
