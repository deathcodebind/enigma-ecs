# Log Package

> **🎯 独立模块计划**
> 
> 本包将从enigma-ecs项目中提取，成为独立的Go module。  
> 零依赖、高性能、适合任何Go项目使用。

A flexible, tracing-style logging package with package-scoped subscriptions.

## Features

- **Multiple log levels**: Trace, Debug, Info, Warn, Error, Fatal
- **Tracing support**: Hierarchical scoping with automatic indentation
- **Package subscriptions**: Filter logs by package name
- **Structured attributes**: Key-value pairs for rich context
- **Pluggable handlers**: Custom output targets (stdout, file, etc.)
- **Thread-safe**: Concurrent logging from multiple goroutines

## Usage

### Basic Logging

```go
package main

import "enigma-ecs/pkg/log"

func main() {
    // Add a handler to output logs
    log.AddHandler(log.NewStdoutHandler())
    
    // Set minimum log level
    log.SetMinLevel(log.LevelInfo)
    
    // Log messages
    log.Info("myapp", "Application started")
    log.Warn("myapp", "Low memory", "available", "100MB")
    log.Error("myapp", "Failed to connect", "host", "db.example.com")
}
```

### Package Subscriptions

Subscribe to logs from specific packages:

```go
// Only show logs from these packages
log.Subscribe("database")
log.Subscribe("auth")

// This will be logged
log.Info("database", "Query executed")

// This will NOT be logged (not subscribed)
log.Info("cache", "Cache miss")
```

### Tracing with Scopes

Create hierarchical trace contexts:

```go
log.Info("service", "Starting initialization")

// Begin a scope (increases indent level)
end := log.BeginScope("service")
defer end() // Restore previous indent level

log.Debug("service", "Loading config")

// Nested scope
end2 := log.BeginScope("service")
defer end2()

log.Trace("service", "Parsing file")
```

Output:
```
14:23:53.827  [service] INFO: Starting initialization
14:23:53.827    [service] DEBUG: Loading config
14:23:53.827      [service] TRACE: Parsing file
```

### Custom Handlers

Create custom handlers for different output targets:

```go
// Stdout handler with formatting
log.AddHandler(log.NewStdoutHandler())

// File handler
fileHandler, err := log.NewFileHandler("app.log")
if err != nil {
    panic(err)
}
log.AddHandler(fileHandler)

// Custom handler
log.AddHandler(func(e *log.Entry) {
    // Send to monitoring service, database, etc.
    fmt.Printf("[%s] %s: %s\n", e.Package, e.Level, e.Message)
})
```

### Filtered Handlers

Wrap handlers with filters:

```go
// Only log errors and above to file
fileHandler, _ := log.NewFileHandler("errors.log")
filteredHandler := log.NewFilteredHandler(log.LevelError, fileHandler)
log.AddHandler(filteredHandler)

// Only log from specific packages
packages := map[string]bool{"auth": true, "database": true}
packageHandler := log.NewPackageFilteredHandler(packages, log.NewStdoutHandler())
log.AddHandler(packageHandler)
```

## API Reference

### Logger

- `NewLogger() *Logger` - Create a new logger instance
- `SetMinLevel(level Level)` - Set minimum log level
- `Subscribe(pkg string)` - Subscribe to logs from a package
- `Unsubscribe(pkg string)` - Unsubscribe from a package
- `AddHandler(h Handler)` - Add a log handler
- `BeginScope(pkg string) func()` - Begin a trace scope, returns closer function

### Log Functions

- `Trace(pkg, message string, attrs ...interface{})`
- `Debug(pkg, message string, attrs ...interface{})`
- `Info(pkg, message string, attrs ...interface{})`
- `Warn(pkg, message string, attrs ...interface{})`
- `Error(pkg, message string, attrs ...interface{})`
- `Fatal(pkg, message string, attrs ...interface{})`

Attributes are key-value pairs: `log.Info("pkg", "msg", "key1", "value1", "key2", value2)`

### Handlers

- `NewStdoutHandler() Handler` - Output to stdout with formatting
- `NewFileHandler(filename string) (Handler, error)` - Output to file
- `NewFilteredHandler(minLevel Level, handler Handler) Handler` - Level filtering
- `NewPackageFilteredHandler(packages map[string]bool, handler Handler) Handler` - Package filtering

## Example

See [examples/logging/main.go](../../examples/logging/main.go) for a complete example.
