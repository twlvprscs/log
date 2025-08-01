package log

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// setupContextLoggerTest creates an observer logger and sets it as the global logger
func setupContextLoggerTest() (*observer.ObservedLogs, func()) {
	// Create an observer core and logs
	core, observedLogs := observer.New(zapcore.DebugLevel)

	// Replace the global logger with our observer logger
	originalLogger := zap.L()
	zap.ReplaceGlobals(zap.New(core))

	// Return the observed logs and a cleanup function
	cleanup := func() {
		zap.ReplaceGlobals(originalLogger)
	}

	return observedLogs, cleanup
}

// TestStash tests the Stash function
func TestStash(t *testing.T) {
	// Create a base context
	ctx := context.Background()

	// Stash a field in the context
	ctx = Stash(ctx, zap.String("request_id", "abc-123"))

	// Stash another field in the context
	ctx = Stash(ctx, zap.String("user_id", "user-456"))

	// We can't directly access the fields in the context because the key is private
	// Instead, we'll test the functionality by using the Ctx function and verifying
	// that the fields are included in the log entries

	// Check that we can retrieve the context and log with it
	observedLogs, cleanup := setupContextLoggerTest()
	defer cleanup()

	// Get a logger from the context and log a message
	logger := Ctx(ctx)
	logger.Info("Test message")

	// Verify the log entry contains the fields
	logs := observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", entry.Message)
	}

	// Check for the request_id field
	contextMap := entry.ContextMap()
	requestID, ok := contextMap["request_id"]
	if !ok {
		t.Error("Field 'request_id' not found in log entry")
	} else if requestID != "abc-123" {
		t.Errorf("Expected 'request_id' to be 'abc-123', got '%v'", requestID)
	}

	// Check for the user_id field
	userID, ok := contextMap["user_id"]
	if !ok {
		t.Error("Field 'user_id' not found in log entry")
	} else if userID != "user-456" {
		t.Errorf("Expected 'user_id' to be 'user-456', got '%v'", userID)
	}
}

// TestCtx tests the Ctx function
func TestCtx(t *testing.T) {
	// Setup test
	observedLogs, cleanup := setupContextLoggerTest()
	defer cleanup()

	// Create a context with no fields
	ctx := context.Background()

	// Get a logger from the context
	logger := Ctx(ctx)

	// Log a message
	logger.Info("Test message")

	// Verify the log entry
	logs := observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", entry.Message)
	}

	// Create a context with fields
	ctx = Stash(ctx, zap.String("request_id", "abc-123"))

	// Reset the observed logs
	observedLogs.TakeAll()

	// Get a logger from the context with fields
	logger = Ctx(ctx)

	// Log a message
	logger.Info("Test message with fields")

	// Verify the log entry contains the fields
	logs = observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry = logs[0]
	if entry.Message != "Test message with fields" {
		t.Errorf("Expected message 'Test message with fields', got '%s'", entry.Message)
	}

	// Check for the request_id field
	contextMap := entry.ContextMap()
	requestID, ok := contextMap["request_id"]
	if !ok {
		t.Error("Field 'request_id' not found in log entry")
	} else if requestID != "abc-123" {
		t.Errorf("Expected 'request_id' to be 'abc-123', got '%v'", requestID)
	}
}

// TestContextLoggerMethods tests the methods of the ContextLogger struct
func TestContextLoggerMethods(t *testing.T) {
	// Setup test
	observedLogs, cleanup := setupContextLoggerTest()
	defer cleanup()

	// Create a context with fields
	ctx := context.Background()
	ctx = Stash(ctx, zap.String("request_id", "abc-123"))

	// Get a logger from the context
	logger := Ctx(ctx)

	// Test Debug method
	logger.Debug("debug message")

	// Test Info method
	logger.Info("info message")

	// Test Warn method
	logger.Warn("warn message")

	// Test Error method
	logger.Error("error message")

	// Test DPanic method
	logger.DPanic("dpanic message")

	// We don't test Panic and Fatal because they would terminate the test process

	// Verify the log entries
	logs := observedLogs.All()
	if len(logs) != 5 {
		t.Fatalf("Expected 5 log entries, got %d", len(logs))
	}

	// Check the levels and messages
	expectedLevels := []zapcore.Level{
		zapcore.DebugLevel,
		zapcore.InfoLevel,
		zapcore.WarnLevel,
		zapcore.ErrorLevel,
		zapcore.DPanicLevel,
	}

	expectedMessages := []string{
		"debug message",
		"info message",
		"warn message",
		"error message",
		"dpanic message",
	}

	for i, entry := range logs {
		if entry.Level != expectedLevels[i] {
			t.Errorf("Expected level %v, got %v", expectedLevels[i], entry.Level)
		}

		if entry.Message != expectedMessages[i] {
			t.Errorf("Expected message '%s', got '%s'", expectedMessages[i], entry.Message)
		}

		// Check that each entry has the request_id field
		contextMap := entry.ContextMap()
		requestID, ok := contextMap["request_id"]
		if !ok {
			t.Errorf("Field 'request_id' not found in log entry %d", i)
		} else if requestID != "abc-123" {
			t.Errorf("Expected 'request_id' to be 'abc-123', got '%v'", requestID)
		}
	}
}

// TestContextLoggerWith tests the With method of the ContextLogger struct
func TestContextLoggerWith(t *testing.T) {
	// Setup test
	observedLogs, cleanup := setupContextLoggerTest()
	defer cleanup()

	// Create a context with fields
	ctx := context.Background()
	ctx = Stash(ctx, zap.String("request_id", "abc-123"))

	// Get a logger from the context
	logger := Ctx(ctx)

	// Create a new logger with additional fields
	newLogger := logger.With(zap.String("component", "test"))

	// Log a message with the new logger
	newLogger.Info("Test message")

	// Verify the log entry contains both fields
	logs := observedLogs.All()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", entry.Message)
	}

	// Check for the request_id field
	contextMap := entry.ContextMap()
	requestID, ok := contextMap["request_id"]
	if !ok {
		t.Error("Field 'request_id' not found in log entry")
	} else if requestID != "abc-123" {
		t.Errorf("Expected 'request_id' to be 'abc-123', got '%v'", requestID)
	}

	// Check for the component field
	component, ok := contextMap["component"]
	if !ok {
		t.Error("Field 'component' not found in log entry")
	} else if component != "test" {
		t.Errorf("Expected 'component' to be 'test', got '%v'", component)
	}
}

// TestContextLoggerSync tests the Sync method of the ContextLogger struct
func TestContextLoggerSync(t *testing.T) {
	// Setup test
	_, cleanup := setupContextLoggerTest()
	defer cleanup()

	// Create a context
	ctx := context.Background()

	// Get a logger from the context
	logger := Ctx(ctx)

	// Call the Sync method
	// This just tests that Sync doesn't panic
	err := logger.Sync()
	if err != nil {
		// Some implementations of zap.Logger.Sync() return an error
		// on certain platforms, so we don't fail the test if it returns an error
		t.Logf("Sync() returned error: %v", err)
	}
}
