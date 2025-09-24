package main

import (
	"time"

	"github.com/hoanle396/logger"
)

func main() {
	// Example 1: Using the default global logger
	logger.Info("Starting application...")
	logger.Debug("This is a debug message")
	logger.Verbose("This verbose message won't show by default")
	logger.Success("Operation completed successfully!")
	logger.Warning("This is a warning message")
	logger.Error("This is an error message")

	println("\n--- Demonstrating different log levels ---")

	// Show all log levels by setting to VERBOSE
	logger.SetLevel(logger.VERBOSE)
	logger.Info("Now showing all log levels:")
	logger.Verbose("This is a verbose message (now visible)")
	logger.Debug("This is a debug message")
	logger.Info("This is an info message")
	logger.Success("This is a success message")
	logger.Warning("This is a warning message")
	logger.Error("This is an error message")

	println("\n--- Demonstrating logger configuration ---")

	// Example 3: Configuring logger settings
	customLogger := logger.NewLogger()
	customLogger.SetColorized(true)
	customLogger.SetShowTime(true)
	customLogger.SetPrefix("MY APP")
	customLogger.SetLevel(logger.DEBUG)

	customLogger.Info("Custom logger without timestamp")
	customLogger.Debug("Custom debug message")
	customLogger.Success("Custom success message")

	println("\n--- Demonstrating formatted messages ---")

	// Example 4: Using formatted messages
	username := "Alice"
	userID := 12345
	loginTime := time.Now()

	logger.Info("User %s (ID: %d) logged in", username, userID)
	logger.Success("Login successful at %s", loginTime.Format("15:04:05"))
	logger.Warning("User %s has %d failed login attempts", username, 3)
	logger.Error("Failed to authenticate user %s", username)

	println("\n--- Demonstrating application workflow ---")

	// Example 6: Real-world application workflow
	appLogger := logger.NewLogger()
	appLogger.SetPrefix("APP")

	appLogger.Info("Application starting up...")

	// Simulate application initialization
	appLogger.Debug("Loading configuration...")
	time.Sleep(100 * time.Millisecond)
	appLogger.Success("Configuration loaded successfully")

	appLogger.Debug("Connecting to database...")
	time.Sleep(200 * time.Millisecond)
	appLogger.Success("Database connection established")

	appLogger.Debug("Starting HTTP server...")
	time.Sleep(150 * time.Millisecond)
	appLogger.Success("HTTP server started on port 8080")

	appLogger.Info("Application ready to accept requests")

	// Simulate some operations
	appLogger.Info("Processing user request...")
	appLogger.Debug("Validating input parameters")
	appLogger.Debug("Querying database")
	appLogger.Success("Request processed successfully")

	// Simulate a warning condition
	appLogger.Warning("High memory usage detected: 85%%")

	// Simulate an error (but don't exit)
	appLogger.Error("Failed to send notification email to user@example.com")

	appLogger.Info("Application workflow demonstration completed")

	// Note: Fatal example is commented out as it would exit the program
	logger.Fatal("This would exit the program with status 1")
}
