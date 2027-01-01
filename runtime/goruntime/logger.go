package goruntime

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
)

// Logger defines the logging interface for the ASN.1 codec runtime.
// Users can provide a custom implementation via SetLogger.
type Logger interface {
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
}

// slogAdapter wraps slog.Logger to implement the Logger interface with *f style.
type slogAdapter struct {
	inner *slog.Logger
}

func (s *slogAdapter) Debugf(format string, args ...any) {
	if !s.inner.Enabled(context.Background(), slog.LevelDebug) {
		return
	}
	s.inner.Debug(fmt.Sprintf(format, args...))
}

func (s *slogAdapter) Infof(format string, args ...any) {
	if !s.inner.Enabled(context.Background(), slog.LevelInfo) {
		return
	}
	s.inner.Info(fmt.Sprintf(format, args...))
}

func (s *slogAdapter) Warnf(format string, args ...any) {
	if !s.inner.Enabled(context.Background(), slog.LevelWarn) {
		return
	}
	s.inner.Warn(fmt.Sprintf(format, args...))
}

func (s *slogAdapter) Errorf(format string, args ...any) {
	if !s.inner.Enabled(context.Background(), slog.LevelError) {
		return
	}
	s.inner.Error(fmt.Sprintf(format, args...))
}

// atomicLogger wraps a Logger and provides atomic swap for thread-safe access.
//
// It stores a *Logger rather than the Logger value itself: atomic.Value insists
// that every store use the same concrete type, so swapping in anything other
// than the *slogAdapter created at startup panicked with "store of
// inconsistently typed value into Value". Going through a pointer keeps the
// stored type fixed and lets any implementation be installed.
type atomicLogger struct {
	inner atomic.Pointer[Logger]
}

func newAtomicLogger(l Logger) *atomicLogger {
	a := &atomicLogger{}
	a.inner.Store(&l)
	return a
}

// get returns the currently installed logger.
func (a *atomicLogger) get() Logger {
	return *a.inner.Load()
}

// set installs l as the current logger.
func (a *atomicLogger) set(l Logger) {
	a.inner.Store(&l)
}

func (a *atomicLogger) Debugf(format string, args ...any) {
	a.get().Debugf(format, args...)
}

func (a *atomicLogger) Infof(format string, args ...any) {
	a.get().Infof(format, args...)
}

func (a *atomicLogger) Warnf(format string, args ...any) {
	a.get().Warnf(format, args...)
}

func (a *atomicLogger) Errorf(format string, args ...any) {
	a.get().Errorf(format, args...)
}

// Log is the global runtime logger. The default writes to stderr at WARN level.
// It is safe for concurrent use; use SetLogger/SetLogLevel/SetLogWriter to swap.
var Log Logger = newAtomicLogger(
	&slogAdapter{
		inner: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
	},
)

// SetLogger replaces the global runtime logger with a custom implementation.
// Safe to call from any goroutine.
func SetLogger(l Logger) {
	Log.(*atomicLogger).set(l)
}

// SetLogLevel adjusts the log level of the default text logger.
func SetLogLevel(level slog.Level) {
	Log.(*atomicLogger).set(
		&slogAdapter{
			inner: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})),
		},
	)
}

// SetLogWriter redirects the default text logger to the given writer at DEBUG level.
func SetLogWriter(w io.Writer) {
	Log.(*atomicLogger).set(
		&slogAdapter{
			inner: slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug})),
		},
	)
}

// discardLogger silently discards all log messages.
type discardLogger struct{}

func (discardLogger) Debugf(_ string, _ ...any) {}
func (discardLogger) Infof(_ string, _ ...any)  {}
func (discardLogger) Warnf(_ string, _ ...any)  {}
func (discardLogger) Errorf(_ string, _ ...any) {}

// DiscardLogger returns a Logger that discards all messages.
func DiscardLogger() Logger {
	return &discardLogger{}
}
