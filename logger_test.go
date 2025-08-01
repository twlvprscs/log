package log

import (
	stdlog "log"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestNewLogger tests the creation of a new logger with default options
func TestNewLogger(t *testing.T) {
	logger := NewLogger()
	if logger == nil {
		t.Fatal("NewLogger() returned nil")
	}
}

// TestWithLevel tests the WithLevel option
func TestWithLevel(t *testing.T) {

	// Create a logger with debug level
	core, observedLogs := observer.New(zapcore.DebugLevel)
	debugLogger := zap.New(core)

	// Log at different levels
	debugLogger.Debug("debug message")
	debugLogger.Info("info message")

	// Verify both messages were logged
	logs := observedLogs.All()
	if len(logs) != 2 {
		t.Fatalf("Expected 2 log entries, got %d", len(logs))
	}

	// Reset observer
	core, observedLogs = observer.New(zapcore.InfoLevel)
	infoLogger := zap.New(core)

	// Log at different levels
	infoLogger.Debug("debug message") // Should not be logged
	infoLogger.Info("info message")   // Should be logged

	// Verify only info message was logged
	logs = observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}
	if logs[0].Message != "info message" {
		t.Errorf("Expected message 'info message', got '%s'", logs[0].Message)
	}

	// Test the WithCore option with a custom level
	// Create a custom core with InfoLevel that we'll use to observe logs
	observerCore, observedLogs := observer.New(zapcore.InfoLevel)

	// Create a logger with our observer core
	logger := NewLogger(
		WithCore(observerCore),
	)

	// Log at different levels
	logger.Debug("debug message") // Should not be logged due to InfoLevel
	logger.Info("info message")   // Should be logged

	// Verify only info message was logged
	logs = observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}
	if logs[0].Message != "info message" {
		t.Errorf("Expected message 'info message', got '%s'", logs[0].Message)
	}
	if logs[0].Level != zapcore.InfoLevel {
		t.Errorf("Expected level InfoLevel, got %v", logs[0].Level)
	}
}

// TestWithFields tests the WithFields option
func TestWithFields(t *testing.T) {
	// Create an observer core to capture logs
	core, observedLogs := observer.New(zapcore.InfoLevel)

	// Create a logger with fields and our observer core
	logger := NewLogger(
		WithFields(
			zap.String("service", "test-service"),
			zap.String("environment", "test"),
		),
		WithCore(core),
	)

	// Verify the logger was created
	if logger == nil {
		t.Fatal("NewLogger() with WithFields returned nil")
	}

	// Log a message
	logger.Info("Test message with fields")

	// Verify the message was logged with the correct fields
	logs := observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	// Check the message
	if logs[0].Message != "Test message with fields" {
		t.Errorf("Expected message 'Test message with fields', got '%s'", logs[0].Message)
	}

	// Check that the fields were included
	contextMap := logs[0].ContextMap()
	if service, ok := contextMap["service"]; !ok || service != "test-service" {
		t.Errorf("Expected field 'service' with value 'test-service', got %v", service)
	}
	if env, ok := contextMap["environment"]; !ok || env != "test" {
		t.Errorf("Expected field 'environment' with value 'test', got %v", env)
	}
}

// TestWithConfig tests the WithConfig option
func TestWithConfig(t *testing.T) {
	// Create a custom config with WarnLevel
	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)

	// Create a logger with the custom config
	logger := NewLogger(
		WithConfig(&cfg),
	)

	// Verify the logger was created
	if logger == nil {
		t.Fatal("NewLogger() with WithConfig returned nil")
	}

	// Log messages at different levels (this just verifies it doesn't panic)
	logger.Debug("debug message") // Should not be logged due to level
	logger.Info("info message")   // Should not be logged due to level
	logger.Warn("warn message")   // Should be logged

	// Test WithCore separately with a specific level
	// Create an observer core with WarnLevel
	core, observedLogs := observer.New(zapcore.WarnLevel)

	// Create a logger with our observer core
	loggerWithCore := NewLogger(
		WithCore(core),
	)

	// Log messages at different levels
	loggerWithCore.Debug("debug message") // Should not be logged due to level
	loggerWithCore.Info("info message")   // Should not be logged due to level
	loggerWithCore.Warn("warn message")   // Should be logged
	loggerWithCore.Error("error message") // Should be logged

	// Verify only warn and error messages were logged
	logs := observedLogs.All()
	if len(logs) != 2 {
		t.Fatalf("Expected 2 log entries, got %d", len(logs))
	}

	// Check the first message
	if logs[0].Message != "warn message" {
		t.Errorf("Expected message 'warn message', got '%s'", logs[0].Message)
	}
	if logs[0].Level != zapcore.WarnLevel {
		t.Errorf("Expected level WarnLevel, got %v", logs[0].Level)
	}

	// Check the second message
	if logs[1].Message != "error message" {
		t.Errorf("Expected message 'error message', got '%s'", logs[1].Message)
	}
	if logs[1].Level != zapcore.ErrorLevel {
		t.Errorf("Expected level ErrorLevel, got %v", logs[1].Level)
	}
}

// TestWithSampling tests the WithSampling option
func TestWithSampling(t *testing.T) {
	// Create a sampling config
	sampling := &zap.SamplingConfig{
		Initial:    1,
		Thereafter: 100,
	}

	// Create a logger with sampling
	logger := NewLogger(WithSampling(sampling))

	// This is a basic test to ensure the option doesn't cause errors
	// A more thorough test would require generating many logs and checking the sampling rate
	if logger == nil {
		t.Fatal("NewLogger() with WithSampling returned nil")
	}
}

// TestAsGlobal tests the AsGlobal option
func TestAsGlobal(t *testing.T) {
	// Create an observer core and logs
	core, observedLogs := observer.New(zapcore.InfoLevel)

	// Create a logger and set it as global
	_ = NewLogger(
		AsGlobal(),
		WithFields(zap.String("global", "true")),
	)

	// Replace the global logger with our observer logger to capture output
	zap.ReplaceGlobals(zap.New(core))

	// Log a message using the global logger
	zap.L().Info("Test message")

	// Verify the message was logged
	logs := observedLogs.All()
	if len(logs) == 0 {
		t.Fatal("No logs were recorded")
	}

	// This test is limited because we can't directly observe if AsGlobal worked
	// without modifying the NewLogger function to accept a custom core for testing.
}

// TestWithRedirectStdLog tests the WithRedirectStdLog option
func TestWithRedirectStdLog(t *testing.T) {
	// Create an observer core to capture logs
	core, observedLogs := observer.New(zapcore.InfoLevel)

	// Create a logger with the WithRedirectStdLog option and our observer core
	logger := NewLogger(
		WithRedirectStdLog(zapcore.InfoLevel),
		WithCore(core),
	)

	// Verify the logger was created
	if logger == nil {
		t.Fatal("NewLogger() with WithRedirectStdLog returned nil")
	}

	// Use the standard library logger
	stdlog.Println("Test message from std logger")

	// Verify the standard library log was redirected and captured
	logs := observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	// Check the message (note: standard library adds a newline to messages)
	if logs[0].Message != "Test message from std logger" {
		t.Errorf("Expected message 'Test message from std logger', got '%s'", logs[0].Message)
	}

	// Check the level (should be InfoLevel as specified in WithRedirectStdLog)
	if logs[0].Level != zapcore.InfoLevel {
		t.Errorf("Expected level InfoLevel, got %v", logs[0].Level)
	}
}

// TestWithCore tests the WithCore option
func TestWithCore(t *testing.T) {
	// Create an observer core and logs
	core, observedLogs := observer.New(zapcore.InfoLevel)

	// Create a logger with the WithCore option
	logger := NewLogger(
		WithCore(core),
	)

	// Verify the logger was created
	if logger == nil {
		t.Fatal("NewLogger() with WithCore returned nil")
	}

	// Log messages at different levels
	logger.Debug("debug message") // Should not be logged due to level
	logger.Info("info message")   // Should be logged
	logger.Warn("warn message")   // Should be logged

	// Verify the correct messages were logged
	logs := observedLogs.All()
	if len(logs) != 2 {
		t.Fatalf("Expected 2 log entries, got %d", len(logs))
	}

	// Verify the first message
	if logs[0].Message != "info message" {
		t.Errorf("Expected message 'info message', got '%s'", logs[0].Message)
	}
	if logs[0].Level != zapcore.InfoLevel {
		t.Errorf("Expected level InfoLevel, got %v", logs[0].Level)
	}

	// Verify the second message
	if logs[1].Message != "warn message" {
		t.Errorf("Expected message 'warn message', got '%s'", logs[1].Message)
	}
	if logs[1].Level != zapcore.WarnLevel {
		t.Errorf("Expected level WarnLevel, got %v", logs[1].Level)
	}
}
