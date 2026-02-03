package log

import (
	"fmt"
	"os"
	"strings"
)

// NewStdoutHandler creates a handler that writes to stdout with formatting.
func NewStdoutHandler() Handler {
	return func(e *Entry) {
		indent := strings.Repeat("  ", e.Depth)
		timestamp := e.Time.Format("15:04:05.000")
		fmt.Fprintf(os.Stdout, "%s %s [%s] %s: %s\n",
			timestamp,
			indent,
			e.Package,
			e.Level.String(),
			e.Message,
		)

		// Print attributes if any
		if len(e.Attributes) > 0 {
			for k, v := range e.Attributes {
				fmt.Fprintf(os.Stdout, "%s      %s: %v\n", indent, k, v)
			}
		}
	}
}

// NewFileHandler creates a handler that writes to a file with formatting.
func NewFileHandler(filename string) (Handler, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return func(e *Entry) {
		indent := strings.Repeat("  ", e.Depth)
		timestamp := e.Time.Format("2006-01-02 15:04:05.000")
		fmt.Fprintf(file, "%s %s [%s] %s: %s\n",
			timestamp,
			indent,
			e.Package,
			e.Level.String(),
			e.Message,
		)

		// Print attributes if any
		if len(e.Attributes) > 0 {
			for k, v := range e.Attributes {
				fmt.Fprintf(file, "%s      %s: %v\n", indent, k, v)
			}
		}
	}, nil
}

// NewFilteredHandler wraps a handler with level filtering.
func NewFilteredHandler(minLevel Level, handler Handler) Handler {
	return func(e *Entry) {
		if e.Level >= minLevel {
			handler(e)
		}
	}
}

// NewPackageFilteredHandler wraps a handler with package filtering.
func NewPackageFilteredHandler(packages map[string]bool, handler Handler) Handler {
	return func(e *Entry) {
		if len(packages) == 0 {
			handler(e)
			return
		}
		if packages[e.Package] {
			handler(e)
		}
	}
}
