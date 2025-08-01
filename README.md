# twlvprscs/log

A structured logging package for Go applications built on top of [Uber's Zap](https://github.com/uber-go/zap) logging library. This package provides a simplified API for common logging patterns while maintaining the performance benefits of Zap.

## Features

- **Structured logging** with key-value pairs for better log analysis
- **Multiple logging levels** (Debug, Info, Warn, Error, DPanic, Panic, Fatal)
- **Context-aware logging** to propagate logging fields through your application
- **Global logging functions** for simple use cases
- **Highly configurable** with sensible defaults
- **High performance** leveraging Zap's optimized logging implementation

## Installation

```bash
go get github.com/twlvprscs/log
```

## Basic Usage

### Using Global Functions

The simplest way to use the package is with the global logging functions:

```go
package main

import (
    "time"
    
    "github.com/twlvprscs/log"
    "go.uber.org/zap"
)

func main() {
    // Initialize a default logger and set it as global
    log.NewLogger(log.AsGlobal())
    
    // Use global logging functions
    log.Info("Application started", zap.Int("port", 8080))
    
    // Add structured data to your logs
    log.Debug("Connection established", 
        zap.String("remote_addr", "192.168.1.1:3000"),
        zap.Duration("latency", 5*time.Millisecond),
    )
    
    // Log errors with stack traces
    if err := connectToDatabase(); err != nil {
        log.Error("Database connection failed", zap.Error(err))
    }
    
    // Function defined elsewhere in your code
    // func connectToDatabase() error { ... }
    
    // Ensure logs are flushed before exiting
    defer log.Sync()
}
```

### Creating a Custom Logger

For more control, you can create a custom logger:

```go
package main

import (
    "github.com/twlvprscs/log"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func main() {
    // Create a custom logger with specific options
    logger := log.NewLogger(
        log.WithLevel(zapcore.InfoLevel),
        log.WithFields(
            zap.String("service", "api"),
            zap.String("version", "1.0.0"),
        ),
    )
    
    // Use the logger directly
    logger.Info("Server starting")
    
    // Add more fields to an existing logger
    apiLogger := logger.With(zap.String("component", "auth"))
    apiLogger.Debug("Processing request")
    
    // Ensure logs are flushed
    defer logger.Sync()
}
```

## Advanced Usage

### Context-Aware Logging

The package provides context-aware logging to propagate logging fields through your application:

```go
package main

import (
    "context"
    
    "github.com/twlvprscs/log"
    "go.uber.org/zap"
)

func main() {
    // Initialize the global logger
    log.NewLogger(log.AsGlobal())
    
    // Create a context with logging fields
    ctx := context.Background()
    ctx = log.Stash(ctx, zap.String("request_id", "abc-123"))
    
    // Pass the context to other functions
    processRequest(ctx)
}

func processRequest(ctx context.Context) {
    // Get a logger from the context
    logger := log.Ctx(ctx)
    
    // Log with the fields from the context
    logger.Info("Processing request")
    
    // Add more fields for this specific log
    logger.Debug("Request details", 
        zap.String("path", "/api/users"),
        zap.String("method", "GET"),
    )
    
    // Pass the context to other functions
    validateRequest(ctx)
}

func validateRequest(ctx context.Context) {
    // All logs will include the request_id from the context
    log.Ctx(ctx).Info("Validating request")
}
```

### Custom Configuration

For advanced configuration needs:

```go
package main

import (
    "github.com/twlvprscs/log"
    "go.uber.org/zap"
)

func main() {
    // Create a custom configuration
    cfg := zap.NewProductionConfig()
    cfg.Encoding = "json"
    cfg.OutputPaths = []string{"stdout", "/var/log/app.log"}
    
    // Customize the encoder config
    cfg.EncoderConfig.TimeKey = "timestamp"
    cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    
    // Create a logger with the custom configuration
    logger := log.NewLogger(log.WithConfig(&cfg))
    
    // Use the logger
    logger.Info("Application configured with custom settings")
}
```

### Redirecting Standard Library Logs

Capture logs from the standard library:

```go
package main

import (
    stdlog "log"
    
    "github.com/twlvprscs/log"
    "go.uber.org/zap/zapcore"
)

func main() {
    // Redirect standard library logs to our logger at warning level
    log.NewLogger(
        log.AsGlobal(),
        log.WithRedirectStdLog(zapcore.WarnLevel),
    )
    
    // Standard library logs will now be captured
    stdlog.Println("This will be captured as a warning log")
}
```

## API Reference

### Logger Creation

- `NewLogger(opts ...Option) *zap.Logger`: Creates a new logger with the specified options

### Options

- `WithLevel(level zapcore.Level) Option`: Sets the minimum log level
- `WithSampling(sampling *zap.SamplingConfig) Option`: Configures log sampling
- `AsGlobal() Option`: Sets the logger as the global logger
- `WithFields(fields ...zap.Field) Option`: Adds fields to all log entries
- `WithConfig(cfg *zap.Config) Option`: Sets a custom configuration
- `WithRedirectStdLog(lvl zapcore.Level) Option`: Redirects standard library logs

### Global Functions

- `Debug(msg string, fields ...zap.Field)`: Logs at debug level
- `Info(msg string, fields ...zap.Field)`: Logs at info level
- `Warn(msg string, fields ...zap.Field)`: Logs at warning level
- `Error(msg string, fields ...zap.Field)`: Logs at error level
- `DPanic(msg string, fields ...zap.Field)`: Logs at development panic level
- `Panic(msg string, fields ...zap.Field)`: Logs at panic level and panics
- `Fatal(msg string, fields ...zap.Field)`: Logs at fatal level and exits
- `Sync() error`: Flushes any buffered logs
- `With(fields ...zap.Field) *zap.Logger`: Creates a new logger with additional fields

### Context Functions

- `Stash(parent context.Context, fields ...zap.Field) context.Context`: Stores logging fields in a context
- `Ctx(parent context.Context) ContextLogger`: Gets a logger from a context

## License

This project is licensed under the MIT License - see the LICENSE file for details.