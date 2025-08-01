// Package log provides a structured logging system built on top of Zap.
//
// This package offers three main components:
//
//  1. Context-aware logging: Attach metadata to a context.Context that will be
//     automatically included in all log entries created with that context.
//
//  2. Global logging: Convenience functions that mirror the Zap global logger
//     for simple use cases without context awareness.
//
//  3. Logger configuration: Functional options for configuring the underlying
//     Zap logger with sensible defaults.
//
// The package is designed to be used with Go's standard context package to
// propagate logging metadata through your application's call stack.
package log

import (
	"context"
	"slices"

	"go.uber.org/zap"
)

// ctxKey is a private type used as a key for storing logging metadata in a context.Context.
// Using a custom type for the key ensures no key collisions with other packages.
type ctxKey struct{}

// key is the singleton instance of ctxKey used as the context key for storing log fields.
var key = ctxKey{}

// ContextLogger decorates zap.Logger with context-aware functionality.
// It automatically includes metadata fields stored in a context.Context with every log message.
// This allows for propagating common fields (like request IDs, user IDs, etc.) through
// the call stack without having to pass them explicitly to each logging call.
type ContextLogger struct {
	z    *zap.Logger // The underlying zap logger instance
	meta []zap.Field // Metadata fields extracted from the context
}

// Stash updates a context with variables that will be logged in all calls downstream from this context.
// It stores the provided zap.Field values in the context, which will be automatically included
// in all log entries created using the Ctx function with this context or any derived context.
//
// If the parent context already contains stashed fields, the new fields are appended to the existing ones.
// This allows for accumulating context metadata as the context flows through different parts of the application.
//
// Example:
//
//	ctx := context.Background()
//	ctx = log.Stash(ctx, zap.String("request_id", requestID))
//	// Later in the code or in a different function:
//	log.Ctx(ctx).Info("Processing request", zap.Int("items", count))
//	// The log entry will include both the "request_id" and "items" fields
func Stash(parent context.Context, fields ...zap.Field) context.Context {
	if v := parent.Value(key); v != nil {
		oldMeta, _ := v.([]zap.Field)
		oldMeta = slices.Grow(oldMeta, len(fields))
		return context.WithValue(parent, key, append(oldMeta, fields...))
	}

	return context.WithValue(parent, key, fields)
}

// Ctx returns a logger with any context-scoped metadata attached.
// It extracts any zap.Field values previously stored in the context using the Stash function
// and creates a ContextLogger that will automatically include these fields in all log entries.
//
// The returned ContextLogger uses the global zap logger (zap.L()) as its underlying logger.
// If you need to use a custom logger, you can create a ContextLogger manually and set its fields.
//
// If the context doesn't contain any stashed fields, an empty ContextLogger is returned.
//
// Example:
//
//	// In a middleware or at the entry point of your application:
//	ctx = log.Stash(ctx, zap.String("request_id", requestID))
//
//	// Later in the code:
//	logger := log.Ctx(ctx)
//	logger.Info("Request received", zap.String("path", req.URL.Path))
//	// The log entry will include both the "request_id" and "path" fields
func Ctx(parent context.Context) ContextLogger {
	out := ContextLogger{z: zap.L()}
	if v := parent.Value(key); v != nil {
		meta, ok := v.([]zap.Field)
		if ok {
			out.meta = meta

			return out
		}
	}
	out.meta = make([]zap.Field, 0)

	return out
}

// Debug logs debug-level messages.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// Debug logs are typically verbose and used for detailed troubleshooting information.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Debug(msg string, fields ...zap.Field) {
	logger.z.Debug(msg, append(logger.meta, fields...)...)
}

// Info logs info-level messages.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// Info logs are used for general operational information about the normal functioning of the application.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Info(msg string, fields ...zap.Field) {
	logger.z.Info(msg, append(logger.meta, fields...)...)
}

// Warn logs warning-level messages.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// Warn logs indicate potential issues or unexpected behavior that doesn't prevent the application from working.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Warn(msg string, fields ...zap.Field) {
	logger.z.Warn(msg, append(logger.meta, fields...)...)
}

// Error logs error-level messages.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// Error logs indicate issues that prevented some operation from completing successfully.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Error(msg string, fields ...zap.Field) {
	logger.z.Error(msg, append(logger.meta, fields...)...)
}

// DPanic logs development-panic-level messages.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// If the underlying zap logger is in development mode, this will also panic after logging.
// This level is useful for catching errors that shouldn't occur during development.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) DPanic(msg string, fields ...zap.Field) {
	logger.z.DPanic(msg, append(logger.meta, fields...)...)
}

// Panic logs panic-level messages and then panics.
// It automatically includes any metadata fields from the context in addition to the provided fields.
// This will cause the application to halt with a panic after logging the message.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Panic(msg string, fields ...zap.Field) {
	logger.z.Panic(msg, append(logger.meta, fields...)...)
}

// Fatal logs fatal-level messages and then calls os.Exit(1).
// It automatically includes any metadata fields from the context in addition to the provided fields.
// This will cause the application to halt immediately, bypassing any deferred functions.
//
// Parameters:
//   - msg: The message to log
//   - fields: Additional zap.Field values to include in this specific log entry
func (logger ContextLogger) Fatal(msg string, fields ...zap.Field) {
	logger.z.Fatal(msg, append(logger.meta, fields...)...)
}

// Sync flushes any buffered log entries to their destination.
// This method should typically be called before application termination to ensure
// all log entries are written, especially when using buffered writers.
//
// Returns an error if the underlying zap logger's Sync method returns an error.
//
// Example:
//
//	func main() {
//	    // Application code...
//
//	    // Before exiting, flush any buffered logs
//	    defer log.Ctx(context.Background()).Sync()
//	}
func (logger ContextLogger) Sync() error {
	return logger.z.Sync()
}

// With creates a new ContextLogger with additional fields attached.
// Unlike the context-stashed fields which are extracted from the context,
// these fields are permanently attached to the returned logger instance.
//
// This method is useful for adding fields that are relevant to a specific
// component or subsystem without modifying the context.
//
// Parameters:
//   - fields: The zap.Field values to attach to the new logger
//
// Returns a new ContextLogger with both the original context metadata and the new fields.
//
// Example:
//
//	// Create a logger for a specific component
//	componentLogger := log.Ctx(ctx).With(zap.String("component", "user_service"))
//
//	// Later logs will include both context fields and the component field
//	componentLogger.Info("Operation started")
func (logger ContextLogger) With(fields ...zap.Field) ContextLogger {
	z := logger.z.With(fields...)
	return ContextLogger{z: z, meta: logger.meta}
}
