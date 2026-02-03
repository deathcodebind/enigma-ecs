package log

import (
	"testing"
)

func TestLogger(t *testing.T) {
	logger := NewLogger()
	logger.SetMinLevel(LevelTrace)

	// Collect logged entries
	var entries []*Entry
	logger.AddHandler(func(e *Entry) {
		entries = append(entries, e)
	})

	// Test basic logging
	logger.Info("test", "hello world")
	if len(entries) != 1 || entries[0].Message != "hello world" {
		t.Errorf("Expected 1 entry with 'hello world', got %d entries", len(entries))
	}

	// Test level filtering
	entries = nil
	logger.SetMinLevel(LevelWarn)
	logger.Info("test", "info message")
	if len(entries) != 0 {
		t.Errorf("Expected 0 entries after filtering, got %d", len(entries))
	}

	logger.Warn("test", "warn message")
	if len(entries) != 1 {
		t.Errorf("Expected 1 entry for warn, got %d", len(entries))
	}

	// Test attributes
	entries = nil
	logger.SetMinLevel(LevelTrace)
	logger.Info("test", "with attrs", "key1", "value1", "key2", 42)
	if len(entries) != 1 || len(entries[0].Attributes) != 2 {
		t.Errorf("Expected entry with 2 attributes, got %d", len(entries[0].Attributes))
	}
}

func TestTraceDepth(t *testing.T) {
	logger := NewLogger()
	var entries []*Entry
	logger.AddHandler(func(e *Entry) {
		entries = append(entries, e)
	})

	logger.Info("test", "depth 0")
	if entries[0].Depth != 0 {
		t.Errorf("Expected depth 0, got %d", entries[0].Depth)
	}

	// Begin scope
	end := logger.BeginScope("test")
	entries = nil
	logger.Info("test", "depth 1")
	if entries[0].Depth != 1 {
		t.Errorf("Expected depth 1, got %d", entries[0].Depth)
	}

	// Nested scope
	end2 := logger.BeginScope("test")
	entries = nil
	logger.Info("test", "depth 2")
	if entries[0].Depth != 2 {
		t.Errorf("Expected depth 2, got %d", entries[0].Depth)
	}

	// End nested scope
	end2()
	entries = nil
	logger.Info("test", "back to depth 1")
	if entries[0].Depth != 1 {
		t.Errorf("Expected depth 1 after closing nested scope, got %d", entries[0].Depth)
	}

	// End first scope
	end()
	entries = nil
	logger.Info("test", "back to depth 0")
	if entries[0].Depth != 0 {
		t.Errorf("Expected depth 0 after closing scope, got %d", entries[0].Depth)
	}
}

func TestPackageSubscription(t *testing.T) {
	logger := NewLogger()
	var entries []*Entry
	logger.AddHandler(func(e *Entry) {
		entries = append(entries, e)
	})

	// Subscribe to specific package
	logger.Subscribe("pkgA")

	// Log from pkgA (should be captured)
	logger.Info("pkgA", "message from A")
	if len(entries) != 1 {
		t.Errorf("Expected 1 entry for pkgA, got %d", len(entries))
	}

	// Log from pkgB (should not be captured)
	logger.Info("pkgB", "message from B")
	if len(entries) != 1 {
		t.Errorf("Expected still 1 entry (pkgB not subscribed), got %d", len(entries))
	}

	// Subscribe to pkgB
	logger.Subscribe("pkgB")
	logger.Info("pkgB", "message from B")
	if len(entries) != 2 {
		t.Errorf("Expected 2 entries after subscribing to pkgB, got %d", len(entries))
	}

	// Unsubscribe from pkgA
	logger.Unsubscribe("pkgA")
	logger.Info("pkgA", "message from A (unsubscribed)")
	if len(entries) != 2 {
		t.Errorf("Expected still 2 entries (pkgA unsubscribed), got %d", len(entries))
	}
}

func TestGlobalLogger(t *testing.T) {
	// Reset global state
	globalLogger = NewLogger()

	var entries []*Entry
	AddHandler(func(e *Entry) {
		entries = append(entries, e)
	})

	SetMinLevel(LevelTrace)
	Info("test", "global logger test")

	if len(entries) != 1 || entries[0].Message != "global logger test" {
		t.Errorf("Expected 1 entry via global logger, got %d", len(entries))
	}
}

func TestLevels(t *testing.T) {
	logger := NewLogger()
	logger.SetMinLevel(LevelTrace)

	tests := []struct {
		name  string
		level Level
		logFn func(*Logger)
	}{
		{"Trace", LevelTrace, func(l *Logger) { l.Trace("test", "trace") }},
		{"Debug", LevelDebug, func(l *Logger) { l.Debug("test", "debug") }},
		{"Info", LevelInfo, func(l *Logger) { l.Info("test", "info") }},
		{"Warn", LevelWarn, func(l *Logger) { l.Warn("test", "warn") }},
		{"Error", LevelError, func(l *Logger) { l.Error("test", "error") }},
		{"Fatal", LevelFatal, func(l *Logger) { l.Fatal("test", "fatal") }},
	}

	for _, tc := range tests {
		var entries []*Entry
		logger.AddHandler(func(e *Entry) {
			entries = append(entries, e)
		})

		tc.logFn(logger)
		if len(entries) != 1 || entries[0].Level != tc.level {
			t.Errorf("Expected %s level, got %v", tc.name, entries[0].Level)
		}
	}
}
