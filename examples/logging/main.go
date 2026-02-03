package main

import (
	"enigma-ecs/pkg/log"
)

func main() {
	// Add stdout handler to see logs
	log.AddHandler(log.NewStdoutHandler())

	// Set minimum level
	log.SetMinLevel(log.LevelTrace)

	// Example 1: Basic logging
	log.Info("main", "Application started", "version", "1.0")
	log.Debug("main", "Debug mode enabled")

	// Example 2: Package subscriptions
	log.Subscribe("main")
	log.Subscribe("database")
	log.Subscribe("handler")

	// These will be logged (subscribed packages)
	log.Warn("database", "Connection pool at 80% capacity", "used", 80)
	log.Info("handler", "Processing request", "path", "/api/users", "method", "GET")

	// This will NOT be logged (not subscribed)
	log.Error("cache", "Cache miss for key 'user:123'", "key", "user:123")

	// Example 3: Trace depth / scopes
	log.Info("main", "Starting service initialization")

	end1 := log.BeginScope("main")
	log.Debug("main", "Loading configuration")

	end2 := log.BeginScope("main")
	log.Trace("main", "Reading config file", "path", "/etc/config.yaml")

	end3 := log.BeginScope("main")
	log.Trace("main", "Config file parsed successfully")
	end3()

	end2()
	end1()

	// Example 4: Different log levels
	log.Trace("main", "Trace level message")
	log.Debug("main", "Debug level message")
	log.Info("main", "Info level message")
	log.Warn("main", "Warning level message")
	log.Error("main", "Error level message")

	log.Info("main", "Application finished")
}
