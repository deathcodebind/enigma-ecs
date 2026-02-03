package log

// Level represents a log level.
type Level int

const (
	// LevelTrace is the trace level (most verbose).
	LevelTrace Level = iota
	// LevelDebug is the debug level.
	LevelDebug
	// LevelInfo is the info level.
	LevelInfo
	// LevelWarn is the warning level.
	LevelWarn
	// LevelError is the error level.
	LevelError
	// LevelFatal is the fatal level (least verbose, usually causes shutdown).
	LevelFatal
)

// String returns the string representation of the level.
func (l Level) String() string {
	switch l {
	case LevelTrace:
		return "TRACE"
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}
