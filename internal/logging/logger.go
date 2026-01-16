// Package logging provides structured logging functionality for terraquote.
// It uses Go's standard log/slog package for structured logging with support
// for different output formats and log levels.
package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Logger is the interface for structured logging operations.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	With(args ...any) Logger
	WithContext(ctx context.Context) Logger
}

// loggerImpl implements the Logger interface using slog.
type loggerImpl struct {
	logger *slog.Logger
}

// NewLogger creates a new logger with the specified configuration.
func NewLogger(config Config) Logger {
	var handler slog.Handler

	writer := config.Output
	if writer == nil {
		writer = os.Stderr
	}

	opts := &slog.HandlerOptions{
		Level: config.Level,
	}

	switch strings.ToLower(config.Format) {
	case "json":
		handler = slog.NewJSONHandler(writer, opts)
	case "text", "":
		handler = slog.NewTextHandler(writer, opts)
	default:
		// Default to text format if unknown.
		handler = slog.NewTextHandler(writer, opts)
	}

	return &loggerImpl{
		logger: slog.New(handler),
	}
}

// Debug logs a debug message.
func (l *loggerImpl) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

// Info logs an info message.
func (l *loggerImpl) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

// Warn logs a warning message.
func (l *loggerImpl) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

// Error logs an error message.
func (l *loggerImpl) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

// With creates a new logger with additional attributes.
func (l *loggerImpl) With(args ...any) Logger {
	return &loggerImpl{
		logger: l.logger.With(args...),
	}
}

// WithContext creates a new logger with context.
func (l *loggerImpl) WithContext(ctx context.Context) Logger {
	return &loggerImpl{
		logger: l.logger.With("context", ctx),
	}
}

// Config holds logging configuration.
type Config struct {
	// Level is the minimum log level (debug, info, warn, error).
	Level slog.Level

	// Format is the output format ("json" or "text").
	Format string

	// Output is the output writer (defaults to os.Stderr).
	Output io.Writer
}

// ParseLevel parses a log level string and returns the corresponding slog.Level.
func ParseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// DefaultLogger returns a logger with default configuration.
func DefaultLogger() Logger {
	config := Config{
		Level:  slog.LevelInfo,
		Format: "text",
		Output: os.Stderr,
	}
	return NewLogger(config)
}

// NopLogger returns a no-op logger that discards all log messages.
func NopLogger() Logger {
	return &loggerImpl{
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// SetDefault sets the default logger for the package.
func SetDefault(logger Logger) {
	if impl, ok := logger.(*loggerImpl); ok {
		slog.SetDefault(impl.logger)
	}
}

// FromContext extracts a logger from context, or returns the default logger.
func FromContext(ctx context.Context) Logger {
	if logger, ok := ctx.Value(loggerKey{}).(Logger); ok {
		return logger
	}
	return DefaultLogger()
}

// WithLogger adds a logger to the context.
func WithLogger(ctx context.Context, logger Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, logger)
}

type loggerKey struct{}

// Helper functions for common logging patterns.

// LogError logs an error with context.
func LogError(logger Logger, err error, msg string, args ...any) {
	if err != nil {
		allArgs := append([]any{"error", err}, args...)
		logger.Error(msg, allArgs...)
	}
}

// LogIfError logs an error if it's not nil.
func LogIfError(logger Logger, err error, msg string, args ...any) {
	if err != nil {
		LogError(logger, err, msg, args...)
	}
}

// LogOperation logs the start and end of an operation.
func LogOperation(logger Logger, operation string, fn func() error) error {
	logger.Info("operation_start", "operation", operation)
	err := fn()
	if err != nil {
		logger.Error("operation_failed", "operation", operation, "error", err)
	} else {
		logger.Info("operation_complete", "operation", operation)
	}
	return err
}
