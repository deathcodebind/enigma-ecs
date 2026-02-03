package log

import (
	"fmt"
	"sync"
	"time"
)

// Entry represents a single log entry.
type Entry struct {
	Level      Level
	Package    string
	Message    string
	Depth      int // Trace depth for indentation
	Time       time.Time
	Attributes map[string]interface{}
}

// Handler is called when a log entry is created.
type Handler func(*Entry)

// Logger manages logging with package subscriptions and tracing depth.
type Logger struct {
	mu         sync.RWMutex
	handlers   []Handler
	minLevel   Level
	depth      int
	packages   map[string]bool // Subscribed packages (empty = all)
	depthStack map[string]int  // Per-package depth tracking
}

// NewLogger creates a new logger.
func NewLogger() *Logger {
	return &Logger{
		handlers:   make([]Handler, 0),
		minLevel:   LevelInfo,
		depth:      0,
		packages:   make(map[string]bool),
		depthStack: make(map[string]int),
	}
}

// SetMinLevel sets the minimum log level to output.
func (l *Logger) SetMinLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.minLevel = level
}

// Subscribe subscribes to logs from a specific package.
// If pkg is empty, subscribes to all packages.
func (l *Logger) Subscribe(pkg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if pkg == "" {
		l.packages = make(map[string]bool)
	}
	l.packages[pkg] = true
}

// Unsubscribe unsubscribes from logs of a specific package.
func (l *Logger) Unsubscribe(pkg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.packages, pkg)
}

// AddHandler adds a log handler.
func (l *Logger) AddHandler(h Handler) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.handlers = append(l.handlers, h)
}

// isSubscribed checks if a package is subscribed to.
func (l *Logger) isSubscribed(pkg string) bool {
	if len(l.packages) == 0 {
		return true // Subscribe to all if no specific subscriptions
	}
	return l.packages[pkg]
}

// log creates a log entry and calls handlers if subscribed.
func (l *Logger) log(level Level, pkg string, message string, attrs map[string]interface{}) {
	l.mu.RLock()

	if level < l.minLevel {
		l.mu.RUnlock()
		return
	}

	if !l.isSubscribed(pkg) {
		l.mu.RUnlock()
		return
	}

	handlers := make([]Handler, len(l.handlers))
	copy(handlers, l.handlers)
	depth := l.depth

	l.mu.RUnlock()

	entry := &Entry{
		Level:      level,
		Package:    pkg,
		Message:    message,
		Depth:      depth,
		Time:       time.Now(),
		Attributes: attrs,
	}

	for _, h := range handlers {
		if h != nil {
			h(entry)
		}
	}
}

// Trace logs a trace message.
func (l *Logger) Trace(pkg string, message string, attrs ...interface{}) {
	l.log(LevelTrace, pkg, message, parseAttrs(attrs))
}

// Debug logs a debug message.
func (l *Logger) Debug(pkg string, message string, attrs ...interface{}) {
	l.log(LevelDebug, pkg, message, parseAttrs(attrs))
}

// Info logs an info message.
func (l *Logger) Info(pkg string, message string, attrs ...interface{}) {
	l.log(LevelInfo, pkg, message, parseAttrs(attrs))
}

// Warn logs a warning message.
func (l *Logger) Warn(pkg string, message string, attrs ...interface{}) {
	l.log(LevelWarn, pkg, message, parseAttrs(attrs))
}

// Error logs an error message.
func (l *Logger) Error(pkg string, message string, attrs ...interface{}) {
	l.log(LevelError, pkg, message, parseAttrs(attrs))
}

// Fatal logs a fatal message.
func (l *Logger) Fatal(pkg string, message string, attrs ...interface{}) {
	l.log(LevelFatal, pkg, message, parseAttrs(attrs))
}

// BeginScope increases the trace depth and returns a scope closer.
func (l *Logger) BeginScope(pkg string) func() {
	l.mu.Lock()
	l.depth++
	l.mu.Unlock()

	return func() {
		l.mu.Lock()
		l.depth--
		l.mu.Unlock()
	}
}

// parseAttrs converts alternating key-value arguments to a map.
func parseAttrs(attrs []interface{}) map[string]interface{} {
	if len(attrs) == 0 {
		return nil
	}

	result := make(map[string]interface{})
	for i := 0; i < len(attrs)-1; i += 2 {
		key := fmt.Sprintf("%v", attrs[i])
		result[key] = attrs[i+1]
	}
	return result
}

// Global logger instance
var globalLogger = NewLogger()

// SetMinLevel sets the minimum log level for the global logger.
func SetMinLevel(level Level) {
	globalLogger.SetMinLevel(level)
}

// Subscribe subscribes to logs from a package using the global logger.
func Subscribe(pkg string) {
	globalLogger.Subscribe(pkg)
}

// Unsubscribe unsubscribes from logs of a package using the global logger.
func Unsubscribe(pkg string) {
	globalLogger.Unsubscribe(pkg)
}

// AddHandler adds a handler to the global logger.
func AddHandler(h Handler) {
	globalLogger.AddHandler(h)
}

// Trace logs a trace message using the global logger.
func Trace(pkg string, message string, attrs ...interface{}) {
	globalLogger.Trace(pkg, message, attrs...)
}

// Debug logs a debug message using the global logger.
func Debug(pkg string, message string, attrs ...interface{}) {
	globalLogger.Debug(pkg, message, attrs...)
}

// Info logs an info message using the global logger.
func Info(pkg string, message string, attrs ...interface{}) {
	globalLogger.Info(pkg, message, attrs...)
}

// Warn logs a warning message using the global logger.
func Warn(pkg string, message string, attrs ...interface{}) {
	globalLogger.Warn(pkg, message, attrs...)
}

// Error logs an error message using the global logger.
func Error(pkg string, message string, attrs ...interface{}) {
	globalLogger.Error(pkg, message, attrs...)
}

// Fatal logs a fatal message using the global logger.
func Fatal(pkg string, message string, attrs ...interface{}) {
	globalLogger.Fatal(pkg, message, attrs...)
}

// BeginScope increases trace depth and returns a scope closer using the global logger.
func BeginScope(pkg string) func() {
	return globalLogger.BeginScope(pkg)
}
